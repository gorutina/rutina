// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package methods

import (
	"os"
	"path/filepath"
	"testing"

	"go.lsp.dev/protocol"
)

func TestRewritePrefix(t *testing.T) {
	got, ok := rewritePrefix("/home/mab/Projekte/test/rutina.yaml", "/home/mab/Projekte/test", "/var/www/html")
	if !ok || got != "/var/www/html/rutina.yaml" {
		t.Fatalf("got %q ok=%v", got, ok)
	}
	got, ok = rewritePrefix("/other/rutina.yaml", "/home/mab/Projekte/test", "/var/www/html")
	if ok {
		t.Fatalf("unexpected map %q", got)
	}
}

func TestToLocalAndClient(t *testing.T) {
	s := &Session{
		clientRoot: "/home/mab/Projekte/test",
		localRoot:  "/var/www/html",
	}
	dir, name, full, ok := s.uriToLocal(protocol.DocumentURI("file:///home/mab/Projekte/test/rutina.yaml"))
	if !ok || full != "/var/www/html/rutina.yaml" || name != "rutina.yaml" || dir != "/var/www/html/" {
		t.Fatalf("uriToLocal dir=%q name=%q full=%q", dir, name, full)
	}
	_, _, _, ok = s.uriToLocal(protocol.DocumentURI("git:/rutina.yaml?%7B%22path%22%3A%22%2Frutina.yaml%22%7D"))
	if ok {
		t.Fatal("git URI should be skipped")
	}
	uri := s.localToURI("/var/www/html/rutina-manifest.yaml")
	if string(uri) != "file:///home/mab/Projekte/test/rutina-manifest.yaml" {
		t.Fatalf("localToURI %q", uri)
	}
}

func TestMapByExistingSuffix(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "rutina.yaml")
	if err := os.WriteFile(path, []byte("routines: {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := mapByExistingSuffix("/home/mab/Projekte/test/rutina.yaml", dir)
	if got != path {
		t.Fatalf("got %q want %q", got, path)
	}
}

func TestApplyWorkspaceRootsMissingClientPath(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	s := &Session{}
	s.applyWorkspaceRoots(protocol.InitializeParams{
		WorkspaceFolders: []protocol.WorkspaceFolder{{
			URI: "file:///does/not/exist/on/this/host",
		}},
	})
	if s.clientRoot != "/does/not/exist/on/this/host" {
		t.Fatalf("clientRoot %q", s.clientRoot)
	}
	if s.localRoot != filepath.Clean(cwd) {
		t.Fatalf("localRoot %q want cwd %q", s.localRoot, cwd)
	}
}
