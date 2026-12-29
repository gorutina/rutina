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

// Atom exists checks whether the file or directory exists.
type actionExists struct {
	Path filesys.PathChoice `yaml:"path"`
}

func (actionExists) MetaExamples() []string {
	return []string{`
- exists: "entry::file.txt"
- print: "The file does exist."
  if: "it"
  else:
    - print: "Oops, the file is missing."
`}
}

func (e *actionExists) UnmarshalYAML(ctx context.Context, unmarshal func(any) error) error {
	type A actionExists
	return UnmarshalFlat[filesys.PathChoice](ctx, unmarshal, "exists", "path", (*A)(e))
}

func (e actionExists) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.HasProp("exists", MappingWithFreeForm(&e.Path, state,
		rayo.ReflectsFieldsOn(e, state),
	))
}

func (e *actionExists) run(state *State) (bool, error) {
	root, p, err := filesys.OpenRoot(state, &e.Path)
	if err != nil {
		return false, err
	}
	return filesys.Exists(root, p)
}

func (e *actionExists) Run(state *State) (any, error) {
	return e.run(state)
}

func init() {
	registerAtom("exists", func() Action {
		return &actionExists{}
	})
}
