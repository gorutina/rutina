// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package methods

import (
	"reflect"
	"testing"

	"go.lsp.dev/protocol"
)

func TestResolveYAMLContext(t *testing.T) {
	src := []byte("" +
		"jobs:\n" +
		"  build:\n" +
		"    timeout: 10\n" +
		"    \n" +
		"  other:\n" +
		"steps:\n" +
		"  - name: a\n" +
		"    runs-on: x\n" +
		"  - \n" +
		"key:\n" +
		"\n")

	idx := func(i int) *int { return &i }

	tests := []struct {
		name     string
		line, ch uint32
		kind     contextKind
		path     []pathSeg
		sibs     []string
	}{
		{
			name: "root key empty line indent 0",
			line: 10, ch: 0,
			kind: contextKey,
			path: []pathSeg{},
			sibs: []string{"jobs", "steps", "key"},
		},
		{
			name: "nested mapping empty child indent",
			line: 3, ch: 4,
			kind: contextKey,
			path: []pathSeg{{Key: "jobs"}, {Key: "build"}},
			sibs: []string{"timeout"},
		},
		{
			name: "value after timeout colon",
			line: 2, ch: 13,
			kind: contextValue,
			path: []pathSeg{{Key: "jobs"}, {Key: "build"}, {Key: "timeout"}},
			sibs: []string{"timeout"},
		},
		{
			name: "sequence item after dash",
			line: 8, ch: 4,
			kind: contextSeqItem,
			path: []pathSeg{{Key: "steps"}, {Index: idx(1)}},
		},
		{
			name: "sequence of mappings inside child key",
			line: 7, ch: 5,
			kind: contextKey,
			path: []pathSeg{{Key: "steps"}, {Index: idx(0)}},
			sibs: []string{"name"},
		},
		{
			name: "incomplete key without value",
			line: 9, ch: 4,
			kind: contextValue,
			path: []pathSeg{{Key: "key"}},
			sibs: []string{"jobs", "steps", "key"},
		},
		{
			name: "empty file",
			line: 0, ch: 0,
			kind: contextKey,
			path: []pathSeg{},
		},
		{
			name: "left of mapping key",
			line: 1, ch: 0,
			kind: contextNone,
			path: []pathSeg{},
		},
		{
			name: "at mapping key start",
			line: 1, ch: 2,
			kind: contextNone,
			path: []pathSeg{},
		},
		{
			name: "left of sequence dash",
			line: 6, ch: 0,
			kind: contextNone,
			path: []pathSeg{},
		},
		{
			name: "at sequence dash of keyed item",
			line: 6, ch: 2,
			kind: contextNone,
			path: []pathSeg{},
		},
		{
			name: "at bare sequence dash",
			line: 8, ch: 2,
			kind: contextSeqItem,
			path: []pathSeg{{Key: "steps"}, {Index: idx(1)}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := src
			if tt.name == "empty file" {
				in = []byte("")
			}
			got := resolveYAMLContext(in, protocol.Position{Line: tt.line, Character: tt.ch})
			if got.Kind != tt.kind {
				t.Errorf("kind=%v want %v path=%v", got.Kind, tt.kind, got.Path)
			}
			if !pathEqual(got.Path, tt.path) {
				t.Errorf("path=%v want %v", got.Path, tt.path)
			}
			if tt.sibs != nil && !reflect.DeepEqual(got.SiblingKeys, tt.sibs) {
				t.Errorf("siblings=%v want %v", got.SiblingKeys, tt.sibs)
			}
		})
	}
}

func TestResolveYAMLContextSameIndentSequence(t *testing.T) {
	src := []byte("" +
		"routines:\n" +
		"  init:\n" +
		"    steps:\n" +
		"    - var: x\n" +
		"    - \n")
	idx := func(i int) *int { return &i }
	got := resolveYAMLContext(src, protocol.Position{Line: 4, Character: 6})
	if got.Kind != contextSeqItem {
		t.Fatalf("kind=%v want seq item", got.Kind)
	}
	want := []pathSeg{{Key: "routines"}, {Key: "init"}, {Key: "steps"}, {Index: idx(1)}}
	if !pathEqual(got.Path, want) {
		t.Fatalf("path=%v want %v", got.Path, want)
	}
	if len(got.SiblingKeys) != 0 {
		t.Fatalf("siblings=%v want none on a new sequence item", got.SiblingKeys)
	}
}

func TestResolveYAMLContextSeqItemUnderSameLineKey(t *testing.T) {
	src := []byte("" +
		"routines:\n" +
		"  init:\n" +
		"    steps:\n" +
		"    - async:\n" +
		"      - \n")
	idx := func(i int) *int { return &i }
	got := resolveYAMLContext(src, protocol.Position{Line: 4, Character: 8})
	if got.Kind != contextSeqItem {
		t.Fatalf("kind=%v want seq item", got.Kind)
	}
	want := []pathSeg{
		{Key: "routines"},
		{Key: "init"},
		{Key: "steps"},
		{Index: idx(0)},
		{Key: "async"},
		{Index: idx(0)},
	}
	if !pathEqual(got.Path, want) {
		t.Fatalf("path=%v want %v", got.Path, want)
	}
}

func TestResolveYAMLContextPathChoiceSiblingsStayOnItem(t *testing.T) {
	src := []byte("" +
		"routines:\n" +
		"  init:\n" +
		"    steps:\n" +
		"    - inject_into:\n" +
		"        project_path: x\n" +
		"      \n" +
		"          - exists:\n" +
		"              project_path: y\n" +
		"            \n")
	idx := func(i int) *int { return &i }

	// Sibling of inject_into (same indent as the key, one level above project_path).
	got := resolveYAMLContext(src, protocol.Position{Line: 5, Character: 6})
	if got.Kind != contextKey {
		t.Fatalf("inject sibling kind=%v want key path=%v", got.Kind, got.Path)
	}
	want := []pathSeg{{Key: "routines"}, {Key: "init"}, {Key: "steps"}, {Index: idx(0)}}
	if !pathEqual(got.Path, want) {
		t.Fatalf("inject sibling path=%v want %v", got.Path, want)
	}

	nested := []byte("" +
		"routines:\n" +
		"  init:\n" +
		"    steps:\n" +
		"    - pipe:\n" +
		"        - exists:\n" +
		"            project_path: y\n" +
		"          \n")
	got = resolveYAMLContext(nested, protocol.Position{Line: 6, Character: 10})
	want = []pathSeg{
		{Key: "routines"},
		{Key: "init"},
		{Key: "steps"},
		{Index: idx(0)},
		{Key: "pipe"},
		{Index: idx(0)},
	}
	if !pathEqual(got.Path, want) {
		t.Fatalf("exists sibling path=%v want %v", got.Path, want)
	}

	inside := resolveYAMLContext(nested, protocol.Position{Line: 5, Character: 26})
	wantInside := []pathSeg{
		{Key: "routines"},
		{Key: "init"},
		{Key: "steps"},
		{Index: idx(0)},
		{Key: "pipe"},
		{Index: idx(0)},
		{Key: "exists"},
		{Key: "project_path"},
	}
	if inside.Kind != contextValue || !pathEqual(inside.Path, wantInside) {
		t.Fatalf("inside exists path=%v kind=%v want %v value", inside.Path, inside.Kind, wantInside)
	}
}

func TestResolveYAMLContextFlow(t *testing.T) {
	idx := func(i int) *int { return &i }
	src := []byte("" +
		"routines:\n" +
		"  init:\n" +
		"    steps: [{print: hi}, {\n" +
		"      \n" +
		"    }]\n" +
		"    meta: { timeout: 10, }\n")

	tests := []struct {
		name     string
		line, ch uint32
		kind     contextKind
		path     []pathSeg
		sibs     []string
		flow     bool
	}{
		{
			name: "flow seq empty item",
			line: 2, ch: 12, // after "steps: ["
			kind: contextSeqItem,
			path: []pathSeg{{Key: "routines"}, {Key: "init"}, {Key: "steps"}, {Index: idx(0)}},
			flow: true,
		},
		{
			name: "flow map keys in second seq item",
			line: 3, ch: 6,
			kind: contextKey,
			path: []pathSeg{{Key: "routines"}, {Key: "init"}, {Key: "steps"}, {Index: idx(1)}},
			flow: true,
		},
		{
			name: "flow map after comma",
			line: 5, ch: 24, // after comma
			kind: contextKey,
			path: []pathSeg{{Key: "routines"}, {Key: "init"}, {Key: "meta"}},
			sibs: []string{"timeout"},
			flow: true,
		},
		{
			name: "flow map value",
			line: 5, ch: 21, // after "timeout: "
			kind: contextValue,
			path: []pathSeg{{Key: "routines"}, {Key: "init"}, {Key: "meta"}, {Key: "timeout"}},
			sibs: []string{"timeout"},
			flow: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveYAMLContext(src, protocol.Position{Line: tt.line, Character: tt.ch})
			if got.Kind != tt.kind {
				t.Errorf("kind=%v want %v path=%v", got.Kind, tt.kind, got.Path)
			}
			if got.Flow != tt.flow {
				t.Errorf("flow=%v want %v", got.Flow, tt.flow)
			}
			if !pathEqual(got.Path, tt.path) {
				t.Errorf("path=%v want %v", got.Path, tt.path)
			}
			if tt.sibs != nil && !reflect.DeepEqual(got.SiblingKeys, tt.sibs) {
				t.Errorf("siblings=%v want %v", got.SiblingKeys, tt.sibs)
			}
		})
	}
}

func pathEqual(a, b []pathSeg) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Key != b[i].Key {
			return false
		}
		if (a[i].Index == nil) != (b[i].Index == nil) {
			return false
		}
		if a[i].Index != nil && *a[i].Index != *b[i].Index {
			return false
		}
	}
	return true
}
