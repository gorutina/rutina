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
	"strings"
	"time"

	"github.com/gorutina/rutina/rutinalib"
	"github.com/segmentio/encoding/json"
	"go.lsp.dev/jsonrpc2"
	"go.lsp.dev/protocol"
)

func (o *overlay) updateOpenContent(content string) {
	o.contentMu.Lock()
	o.setOpenContent([]byte(content))
	o.contentMu.Unlock()
}

func (o *overlay) setOpenContent(content []byte) {
	o.openContent = content
	o.hash = sha256.Sum256(content)
}

func (o *overlay) openContentSnapshot() []byte {
	o.contentMu.RLock()
	defer o.contentMu.RUnlock()
	if o.openContent == nil {
		return nil
	}
	out := make([]byte, len(o.openContent))
	copy(out, o.openContent)
	return out
}

func (o *overlay) contentHash() [sha256.Size]byte {
	o.contentMu.RLock()
	defer o.contentMu.RUnlock()
	return o.hash
}

func (o *overlay) setHash(hash [sha256.Size]byte) {
	o.contentMu.Lock()
	o.hash = hash
	o.contentMu.Unlock()
}

func (o *overlay) clearOpenContent() {
	o.contentMu.Lock()
	o.setOpenContent(nil)
	o.contentMu.Unlock()
}

type contentChange struct {
	Range *protocol.Range `json:"range,omitempty"`
	Text  string          `json:"text"`
}

type didChangeParams struct {
	TextDocument   protocol.VersionedTextDocumentIdentifier `json:"textDocument"`
	ContentChanges []contentChange                          `json:"contentChanges"`
}

func (o *overlay) applyContentChanges(changes []contentChange) {
	o.contentMu.Lock()
	defer o.contentMu.Unlock()

	content := []rune(string(o.openContent))
	for _, change := range changes {
		if change.Range == nil {
			content = []rune(change.Text)
			continue
		}
		from, extra := indexFromPosition(int(change.Range.Start.Line), int(change.Range.Start.Character), content)
		to, _ := indexFromPosition(int(change.Range.End.Line), int(change.Range.End.Character), content)
		if to < from {
			to = from
		}
		newContent := append([]rune{}, content[:from]...)
		if extra > 0 {
			newContent = append(newContent, []rune(strings.Repeat(" ", extra))...)
		}
		newContent = append(newContent, []rune(change.Text)...)
		newContent = append(newContent, content[to:]...)
		content = newContent
	}
	o.setOpenContent([]byte(string(content)))
}

func (s *Session) DidOpen(ctx context.Context, reply jsonrpc2.Replier, req jsonrpc2.Request) error {
	var params protocol.DidOpenTextDocumentParams
	if err := json.Unmarshal(req.Params(), &params); err != nil {
		return reply(ctx, nil, fmt.Errorf("%s: %w", jsonrpc2.ErrParse, err))
	}
	dir, name, full, ok := s.uriToLocal(params.TextDocument.URI)
	if !ok || !rutinalib.IsRutinaFile(name) /* && name != rutinalib.ManifestFilename */ {
		return reply(ctx, nil, nil)
	}
	index, existed, err := s.ensureDirectoryIndexed(dir, name)
	if err != nil && index == nil {
		return reply(ctx, nil, nil)
	}
	if existed {
		_ = s.watcher.Remove(full)
	}
	index.overlayFor(name).updateOpenContent(params.TextDocument.Text)
	s.diagnoseOverlay(index, name)
	return reply(ctx, nil, nil)
}

func (s *Session) diagnoseOverlay(index *dirState, name string) {
	if index == nil {
		return
	}
	index.diagnosticMu.Lock()
	defer index.diagnosticMu.Unlock()

	// o := index.overlayFor(name)
	// if name == rutinalib.ManifestFilename {
	// 	content := o.openContentSnapshot()
	// 	if content == nil {
	// 		return
	// 	}
	// 	validateWithRayo(index.diagnosticHandler, o.path, rootSpecForFile(name), content)
	// } else {
	_, _ = index.scanner.ScanFile(index.path, name, nil, nil, map[string]struct{}{})
	// }
	s.reflectDiagnostics(index.diagnosticHandler)
}

func indexFromPosition(line, column int, content []rune) (idx int, extra int) {
	if line < 0 {
		line = 0
	}
	if column < 0 {
		column = 0
	}
	for range line {
		found := false
		for i := range len(content[idx:]) {
			if content[idx+i] == '\n' {
				idx += i + 1
				found = true
				break
			}
		}
		if !found {
			return len(content), column
		}
	}
	end := idx
	for end < len(content) && content[end] != '\n' {
		end++
	}
	if idx+column > end {
		return end, idx + column - end
	}
	return idx + column, 0
}

func (s *Session) DidChange(ctx context.Context, reply jsonrpc2.Replier, req jsonrpc2.Request) error {
	var params didChangeParams
	if err := json.Unmarshal(req.Params(), &params); err != nil {
		return reply(ctx, nil, fmt.Errorf("%s: %w", jsonrpc2.ErrParse, err))
	}
	dir, name, _, ok := s.uriToLocal(params.TextDocument.URI)
	if !ok {
		return reply(ctx, nil, nil)
	}
	index := s.loadDir(dir)
	o := index.overlayFor(name)
	if o == nil {
		return reply(ctx, nil, nil)
	}
	o.applyContentChanges(params.ContentChanges)
	go s.handleFileChange(index, name)
	return reply(ctx, nil, nil)
}

const changeScanDelay = 500 * time.Millisecond

func (s *Session) handleFileChange(index *dirState, name string) {
	o := index.overlayFor(name)

	scan := func() {
		s.diagnoseOverlay(index, name)
	}

	o.scanMu.Lock()
	if o.scanTimer != nil {
		o.scanDirty = true
		o.scanTimer.Reset(changeScanDelay)
		o.scanMu.Unlock()
		return
	}
	o.scanDirty = false
	o.scanTimer = time.AfterFunc(changeScanDelay, func() {
		o.scanMu.Lock()
		dirty := o.scanDirty
		o.scanDirty = false
		o.scanTimer = nil
		o.scanMu.Unlock()
		if dirty {
			scan()
		}
	})
	o.scanMu.Unlock()
	scan()
}

func (s *Session) DidClose(ctx context.Context, reply jsonrpc2.Replier, req jsonrpc2.Request) error {
	var params protocol.DidCloseTextDocumentParams
	if err := json.Unmarshal(req.Params(), &params); err != nil {
		return reply(ctx, nil, fmt.Errorf("%s: %w", jsonrpc2.ErrParse, err))
	}
	dir, name, full, ok := s.uriToLocal(params.TextDocument.URI)
	if !ok {
		return reply(ctx, nil, nil)
	}
	index, _, err := s.ensureDirectoryIndexed(dir, name)
	if err == nil {
		index.overlayFor(name).clearOpenContent()
		_ = s.watcher.Add(full)
	}
	return reply(ctx, nil, nil)
}
