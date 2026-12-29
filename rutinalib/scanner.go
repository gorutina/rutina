// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package rutinalib

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/ast"
	"github.com/goccy/go-yaml/parser"
	"github.com/gookit/color"
	"github.com/gorutina/rutina/rayo"
	"github.com/gorutina/rutina/rayo/tokens"
)

type declarations[T any] struct{}

func (s *Scanner) resetFile(path string) {
	s.diagnosticHandler.Invalidate(path)
}

type fileIndex struct {
	fs    FS
	files map[string]*fileData
}

type fileData = declarations[struct{}]

type Scanner struct {
	index             *fileIndex
	diagnosticHandler DiagnosticHandler
}

func (p *FileProcessor) NewScanner() *Scanner {
	return &Scanner{
		index: &fileIndex{
			fs:    p.fsys,
			files: map[string]*fileData{},
		},
		diagnosticHandler: p.diagnosticHandler,
	}
}

func checkIncludeCycle(includee, includer string, visited map[string]struct{}) error {
	if _, ok := visited[includee]; ok {
		return fmt.Errorf("include cycle between %q and %q", includer, includee)
	}
	same, pathErr := FindSameFile(includee, maps.Keys(visited))
	if pathErr != nil {
		return pathErr
	}
	if same {
		return fmt.Errorf("include cycle between %q and %q", includer, includee)
	}
	return nil
}

func (s *Scanner) handleYAMLError(err error, path string) error {
	var errs []error
	switch err := err.(type) {
	case interface{ Unwrap() []error }:
		errs = err.Unwrap()
	default:
		errs = []error{err}
	}
	for _, err := range errs {
		var diag *Diagnostic
		yamlErr, ok := err.(yaml.Error)
		if ok {
			yamlPos := yamlErr.GetToken().Position
			pos := tokens.Position{Line: yamlPos.Line, Column: yamlPos.Column}
			diag = &Diagnostic{
				File:       path,
				Type:       DiagnosticTypeParseYAML,
				Level:      DiagnosticLevelError,
				Range:      tokens.Range{Start: pos, End: pos},
				Message:    yamlErr.FormatError(color.Enable, true),
				MessageRaw: fmt.Sprintf("YAML: %s", yamlErr.GetMessage()),
			}
		} else {
			pos := tokens.Position{Line: 1, Column: 1}
			diag = &Diagnostic{
				File:       path,
				Type:       DiagnosticTypeParseYAML,
				Level:      DiagnosticLevelError,
				Range:      tokens.Range{Start: pos, End: pos},
				Message:    err.Error(),
				MessageRaw: err.Error(),
			}
		}
		s.diagnosticHandler.Accept(diag)
	}
	return ErrYAMLDecode
}

func (s *Scanner) ScanRoot(dir string, files, activeLayers []string, visited map[string]struct{}) (*Namespace, error) {
	roots, err := s.ScanDir(dir, files, activeLayers, visited)
	if err != nil {
		return nil, err
	}
	root := NewNamespace(dir)
	root.activeLayers = append([]string(nil), activeLayers...)
	for _, layer := range append([]string{""}, activeLayers...) {
		src := roots[layer]
		if src == nil {
			continue
		}
		if err := root.mergeFrom(src, "", true, true, false); err != nil {
			return nil, err
		}
		maps.Copy(root.Commands, src.Commands)
	}
	return root, nil
}

func (s *Scanner) ScanDir(dir string, files, activeLayers []string, visited map[string]struct{}) (map[string]*Namespace, error) {
	var errs []error
	var defaultFiles []string
	var localFiles []string
	for _, file := range files {
		if strings.HasSuffix(file, ".local.yaml") {
			localFiles = append(localFiles, file)
			continue
		}
		defaultFiles = append(defaultFiles, file)
	}
	scanGroup := func(names []string) map[string]*Namespace {
		dsts := map[string]*Namespace{}
		for _, file := range names {
			root, err := s.ScanFile(dir, file, dsts, activeLayers, visited)
			if err != nil {
				errs = append(errs, err)
				continue
			}
			dst, ok := dsts[root.Layer]
			if !ok {
				dst = NewNamespace(dir)
				dst.activeLayers = slices.Clone(activeLayers)
				dsts[root.Layer] = dst
			}
			maps.Copy(dst.Commands, root.Commands)
			err = dst.mergeFrom(root, "", false, true, false)
			if err != nil {
				errs = append(errs, err)
			}
		}
		return dsts
	}
	dsts := scanGroup(defaultFiles)

	for layer, local := range scanGroup(localFiles) {
		dst, ok := dsts[layer]
		if !ok {
			dsts[layer] = local
			continue
		}
		maps.Copy(dst.Commands, local.Commands)
		err := dst.mergeFrom(local, "", true, true, false)
		if err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) != 0 {
		return nil, errors.Join(errs...)
	}
	return dsts, nil
}

func (s *Scanner) ScanBytes(dir, path string, input []byte, dsts map[string]*Namespace, activeLayers []string, visited map[string]struct{}) (*Namespace, error) {
	if _, ok := s.index.files[path]; ok {
		s.resetFile(path)
	}
	s.index.files[path] = &fileData{}
	validator := rayo.NewValidator(
		rayo.SpecifyFromType[Namespace](),
		rayo.ErrorFunc(func(err rayo.Error) {
			tokenRange := err.GetRange()
			s.diagnosticHandler.Accept(&Diagnostic{
				File:       path,
				Type:       DiagnosticTypeRayo,
				Level:      DiagnosticLevelError,
				Range:      tokenRange,
				Token:      err.GetToken(),
				Message:    err.Error(),
				MessageRaw: err.Error(),
			})
		}),
	)
	file, yamlErr := parser.ParseBytes(input, parser.ParseComments)
	if yamlErr != nil {
		return nil, s.handleYAMLError(yamlErr, path)
	}
	body := file.Docs[0].Body
	if !validator.Validate(body) {
		return nil, ErrDiagnostics
	}
	root := NewNamespace("")
	root.dir = dir
	root.activeLayers = append([]string(nil), activeLayers...)
	if body == nil {
		return root, nil
	}
	if body.Type() == ast.CommentType {
		return root, nil
	}
	dec := yaml.NewDecoder(bytes.NewReader(input))
	ctx := context.WithValue(context.Background(), "decoder", dec)
	if err := dec.DecodeFromNodeContext(ctx, body, root); err != nil {
		return nil, s.handleYAMLError(err, path)
	}
	for name := range root.Routines {
		root.Commands[name] = struct{}{}
	}
	return root, nil
}

func (s *Scanner) ScanFile(dir, name string, dsts map[string]*Namespace, activeLayers []string, visited map[string]struct{}) (*Namespace, error) {
	p := filepath.Join(dir, name)
	input, err := s.index.fs.ReadFile(p)
	if err != nil {
		return nil, err
	}
	return s.ScanBytes(dir, p, input, dsts, activeLayers, visited)
}
