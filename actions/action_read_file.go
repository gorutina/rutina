// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package actions

import (
	"context"

	"github.com/gorutina/rutina/actions/filesys"
	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
	. "github.com/gorutina/rutina/yamldata"
)

// Atom read_file reads the content of a file and returns it as a string.
type actionReadFile struct {
	Path filesys.PathChoice `yaml:"path"`
}

func (actionReadFile) MetaExamples() []string {
	return []string{`
# Assuming there is a file answer.txt with text "42":
- read_file: "entry::answer.txt"
- print: "Content: ${{ it }}" # Prints: Content: 42
`}
}

func (r *actionReadFile) UnmarshalYAML(ctx context.Context, unmarshal func(any) error) error {
	type A actionReadFile
	return UnmarshalFlat[filesys.PathChoice](ctx, unmarshal, "read_file", "path", (*A)(r))
}

func (r actionReadFile) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.HasProp("read_file", MappingWithFreeForm(&r.Path, state,
		rayo.ReflectsFieldsOn(r, state),
	))
}

func (r *actionReadFile) run(state *State) (string, error) {
	root, p, err := filesys.OpenRoot(state, &r.Path)
	if err != nil {
		return "", err
	}
	b, err := root.ReadFile(p)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (r *actionReadFile) Run(state *State) (any, error) {
	return r.run(state)
}

func init() {
	registerAtom("read_file", func() Action {
		return &actionReadFile{}
	})
}
