// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package methods

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"go.lsp.dev/protocol"
)

func clientWorkspaceRoot(params protocol.InitializeParams) string {
	if len(params.WorkspaceFolders) == 0 {
		return ""
	}
	filename, ok := fileURIPath(protocol.DocumentURI(params.WorkspaceFolders[0].URI))
	if !ok {
		return ""
	}
	return filepath.Clean(filename)
}

func (s *Session) applyWorkspaceRoots(params protocol.InitializeParams) {
	s.clientRoot = clientWorkspaceRoot(params)
	cwd, err := os.Getwd()
	if err != nil {
		cwd = ""
	}
	s.localRoot = filepath.Clean(cwd)
	if s.clientRoot == "" {
		return
	}
	if _, err := os.Stat(s.clientRoot); err == nil {
		s.localRoot = s.clientRoot
	}
}

func rewritePrefix(path, from, to string) (string, bool) {
	if from == "" || to == "" || from == to {
		return path, false
	}
	path = filepath.Clean(path)
	from = filepath.Clean(from)
	to = filepath.Clean(to)
	rel, err := filepath.Rel(from, path)
	if err != nil || strings.HasPrefix(rel, "..") {
		return path, false
	}
	return filepath.Join(to, rel), true
}

func mapByExistingSuffix(clientPath, localRoot string) string {
	if localRoot == "" {
		return clientPath
	}
	clientPath = filepath.Clean(clientPath)
	parts := strings.Split(clientPath, string(filepath.Separator))
	if parts[0] == "" {
		parts = parts[1:]
	}
	for i := 0; i < len(parts); i++ {
		cand := filepath.Join(append([]string{localRoot}, parts[i:]...)...)
		if _, err := os.Stat(cand); err == nil {
			return cand
		}
	}
	return clientPath
}

func (s *Session) toLocal(clientPath string) string {
	clientPath = filepath.Clean(clientPath)
	if mapped, ok := rewritePrefix(clientPath, s.clientRoot, s.localRoot); ok {
		return mapped
	}
	if _, err := os.Stat(clientPath); err == nil {
		return clientPath
	}
	return mapByExistingSuffix(clientPath, s.localRoot)
}

func (s *Session) toClient(localPath string) string {
	localPath = filepath.Clean(localPath)
	if mapped, ok := rewritePrefix(localPath, s.localRoot, s.clientRoot); ok {
		return mapped
	}
	return localPath
}

func (s *Session) uriToLocal(uri protocol.DocumentURI) (dir, name, full string, ok bool) {
	filename, ok := fileURIPath(uri)
	if !ok {
		return "", "", "", false
	}
	full = s.toLocal(filename)
	dir, name = filepath.Split(full)
	return dir, name, full, true
}

func fileURIPath(uri protocol.DocumentURI) (string, bool) {
	u, err := url.ParseRequestURI(string(uri))
	if err != nil || u.Scheme != "file" {
		return "", false
	}
	return u.Path, true
}

func (s *Session) localToURI(localPath string) protocol.DocumentURI {
	p := s.toClient(localPath)
	return protocol.DocumentURI((&url.URL{Scheme: "file", Path: p}).String())
}
