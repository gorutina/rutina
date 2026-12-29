// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package methods

import (
	"testing"

	"go.lsp.dev/protocol"
)

func TestValidateManifestWithRayo(t *testing.T) {
	h := &diagnosticHandler{
		diagnostics: map[string][]protocol.Diagnostic{},
		invalidate:  func(string) {},
	}
	path := "/tmp/rutina-manifest.yaml"
	src := []byte("name: 1\n")
	validateWithRayo(h, path, rootSpecForFile("rutina-manifest.yaml"), src)
	if len(h.diagnostics[path]) == 0 {
		t.Fatal("expected Rayo diagnostics for invalid manifest name")
	}
}

func TestValidateNamespaceWithRayo(t *testing.T) {
	h := &diagnosticHandler{
		diagnostics: map[string][]protocol.Diagnostic{},
		invalidate:  func(string) {},
	}
	path := "/tmp/rutina.yaml"
	src := []byte("routines: 1\n")
	validateWithRayo(h, path, rootSpecForFile("rutina.yaml"), src)
	if len(h.diagnostics[path]) == 0 {
		t.Fatal("expected Rayo diagnostics for invalid routines")
	}
}

func TestValidateManifestWithRayoOk(t *testing.T) {
	h := &diagnosticHandler{
		diagnostics: map[string][]protocol.Diagnostic{},
		invalidate:  func(string) {},
	}
	path := "/tmp/rutina-manifest.yaml"
	src := []byte("name: demo\n")
	validateWithRayo(h, path, rootSpecForFile("rutina-manifest.yaml"), src)
	if len(h.diagnostics[path]) != 0 {
		t.Fatalf("unexpected diagnostics: %v", h.diagnostics[path])
	}
}
