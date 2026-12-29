// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package methods

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/gorutina/rutina/rutinalib"
	"go.lsp.dev/jsonrpc2"
	"go.lsp.dev/protocol"
)

type dirState struct {
	*diagnosticHandler
	scanner      *rutinalib.Scanner
	diagnosticMu sync.Mutex
	path         string
	paths        map[string]*overlay
}

type Session struct {
	ctx                       context.Context
	conn                      jsonrpc2.Conn
	indexedDirs               sync.Map
	watcher                   *fsnotify.Watcher
	clientRoot                string
	localRoot                 string
	completionDocumentationMu sync.Mutex
	completionDocumentation   map[string]completionDocumentation
}

func StartSession(ctx context.Context, conn jsonrpc2.Conn) (w *Session, err error) {
	session := &Session{}
	session.ctx = ctx
	session.conn = conn
	session.watcher, err = fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	go session.runWatcher()
	return session, nil
}

type diagnosticHandler struct {
	diagnostics map[string][]protocol.Diagnostic
	invalidate  func(string)
}

func (h *diagnosticHandler) Accept(d *rutinalib.Diagnostic) {
	h.diagnostics[d.File] = append(h.diagnostics[d.File], protocol.Diagnostic{
		Range: protocol.Range{
			Start: protocol.Position{
				Line:      uint32(d.Range.Start.Line - 1),
				Character: uint32(d.Range.Start.Column - 1),
			},
			End: protocol.Position{
				Line:      uint32(d.Range.End.Line - 1),
				Character: uint32(d.Range.End.Column - 1),
			},
		},
		Severity: map[rutinalib.DiagnosticLevel]protocol.DiagnosticSeverity{
			rutinalib.DiagnosticLevelError: protocol.DiagnosticSeverityError,
		}[d.Level],
		Message: d.MessageRaw,
		Source:  "Rutina",
	})
}

func (h *diagnosticHandler) Invalidate(file string) {
	delete(h.diagnostics, file)
	h.invalidate(file)
}

func (s *Session) ensureDirectoryIndexed(dir, name string) (*dirState, bool, error) {
	if index, exists := s.indexedDirs.Load(dir); exists {
		return index.(*dirState), true, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, false, err
	}
	index := &dirState{
		path:  dir,
		paths: map[string]*overlay{},
	}
	index.diagnosticHandler = &diagnosticHandler{
		diagnostics: map[string][]protocol.Diagnostic{},
		invalidate: func(name string) {
			s.reflectSingle(name, []protocol.Diagnostic{})
		},
	}
	p := rutinalib.NewFileProcessor(s, index.diagnosticHandler)
	index.scanner = p.NewScanner()
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		currentName := entry.Name()
		full := filepath.Join(dir, currentName)
		if currentName == name {
			continue
		}
		if currentName != rutinalib.KnownFilename {
			if !strings.HasPrefix(currentName, rutinalib.KnownFilePrefix) {
				continue
			}
			if !strings.HasSuffix(currentName, rutinalib.YAMLExtension) {
				continue
			}
		}
		if err := s.watcher.Add(full); err != nil {
			return index, false, err
		}
	}
	s.indexedDirs.Store(dir, index)
	files, _ := rutinalib.LoadCurrentDir(s, dir)
	index.diagnosticMu.Lock()
	if files != nil {
		_, _ = index.scanner.ScanDir(dir, files, nil, map[string]struct{}{})
	}
	s.reflectDiagnostics(index.diagnosticHandler)
	index.diagnosticMu.Unlock()
	return index, false, nil
}

func (s *Session) reflectSingle(file string, diags []protocol.Diagnostic) {
	_ = s.conn.Notify(
		s.ctx,
		protocol.MethodTextDocumentPublishDiagnostics,
		protocol.PublishDiagnosticsParams{
			URI:         s.localToURI(file),
			Diagnostics: diags,
		},
	)
}

func (s *Session) reflectDiagnostics(h *diagnosticHandler) {
	for name, diags := range h.diagnostics {
		s.reflectSingle(name, diags)
	}
}

type overlay struct {
	path        string
	contentMu   sync.RWMutex
	openContent []byte
	hash        [sha256.Size]byte
	scanMu      sync.Mutex
	scanTimer   *time.Timer
	scanDirty   bool
}

func (d *dirState) overlayFor(name string) *overlay {
	if d == nil {
		return nil
	}
	o := d.paths[name]
	if o == nil {
		o = &overlay{path: filepath.Join(d.path, name)}
		d.paths[name] = o
	}
	return o
}

func (*Session) Open(name string) (fs.File, error) {
	return os.Open(name)
}

func (*Session) ReadDir(name string) ([]fs.DirEntry, error) {
	return os.ReadDir(name)
}

func (s *Session) ReadFile(full string) ([]byte, error) {
	dir, name := filepath.Split(full)
	entries, ok := s.indexedDirs.Load(dir)
	if !ok {
		return os.ReadFile(full)
	}
	index := entries.(*dirState)
	o := index.overlayFor(name)
	if content := o.openContentSnapshot(); content != nil {
		return content, nil
	}
	content, err := os.ReadFile(full)
	if err != nil {
		return nil, err
	}
	o.setHash(sha256.Sum256(content))
	return content, nil
}

const watchDelay = 50 * time.Millisecond

func (s *Session) runWatcher() {
	timer := time.NewTimer(watchDelay)
	defer timer.Stop()

	var queue []fsnotify.Event
	queueIndexes := map[string]int{}

	for {
		select {
		case <-s.ctx.Done():
			return

		case <-timer.C:
			events := queue
			queue = nil
			clear(queueIndexes)

			for _, event := range events {
				switch {
				case event.Op.Has(fsnotify.Create | fsnotify.Write):
					fmt.Fprintln(os.Stderr, "written")
					dir, name := filepath.Split(event.Name)
					index, _, err := s.ensureDirectoryIndexed(dir, name)
					if err != nil {
						continue
					}
					var oldHash [sha256.Size]byte
					o, exists := index.paths[name]
					if exists {
						oldHash = o.contentHash()
					}
					content, err := s.ReadFile(event.Name)
					if err != nil {
						continue
					}
					o, exists = index.paths[name]
					if exists && o.contentHash() == oldHash {
						continue
					}
					index.diagnosticMu.Lock()
					// if name == rutinalib.ManifestFilename {
					// 	validateWithRayo(index.diagnosticHandler, event.Name, rootSpecForFile(name), content)
					// } else {
					_, _ = index.scanner.ScanBytes(dir, event.Name, content, nil, nil, map[string]struct{}{})
					// }
					s.reflectDiagnostics(index.diagnosticHandler)
					index.diagnosticMu.Unlock()
				case event.Op.Has(fsnotify.Rename | fsnotify.Remove):
					fmt.Fprintln(os.Stderr, "removed")
					dir, name := filepath.Split(event.Name)
					index := s.loadDir(dir)
					if o := index.overlayFor(name); o != nil {
						o.clearOpenContent()
					}
				}
			}

			timer.Reset(watchDelay)

		case event, ok := <-s.watcher.Events:
			if !ok {
				continue
			}
			timer.Reset(watchDelay)
			idx, ok := queueIndexes[event.Name]
			if ok {
				queue = append(queue[:idx], queue[idx+1:]...)
				queue = append(queue, event)
				continue
			}
			queueIndexes[event.Name] = len(queue)
			queue = append(queue, event)

		case _, ok := <-s.watcher.Errors:
			if !ok {
				continue
			}
			// do something
		}
	}
}

func (s *Session) loadDir(dir string) *dirState {
	entries, ok := s.indexedDirs.Load(dir)
	if !ok {
		return nil
	}
	index, _ := entries.(*dirState)
	return index
}
