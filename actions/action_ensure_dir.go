// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package actions

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/gorutina/rutina/actions/filesys"
	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
	. "github.com/gorutina/rutina/yamldata"
)

// Atom ensure_dir creates a directory, including missing parents.
//
// If the path already exists and is a directory, the atom does nothing. If it
// exists and is not a directory, the atom fails.
type actionEnsureDir struct {
	Path filesys.PathChoice `yaml:"path"`
}

func (actionEnsureDir) MetaExamples() []string {
	return []string{`
- ensure_dir: "entry::build/out"
`}
}

func (e *actionEnsureDir) UnmarshalYAML(ctx context.Context, unmarshal func(any) error) error {
	type A actionEnsureDir
	return UnmarshalFlat[filesys.PathChoice](ctx, unmarshal, "ensure_dir", "path", (*A)(e))
}

func (e actionEnsureDir) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.HasProp("ensure_dir", MappingWithFreeForm(&e.Path, state,
		rayo.ReflectsFieldsOn(e, state),
	))
}

func (e *actionEnsureDir) run(state *State) error {
	root, p, err := filesys.OpenRoot(state, &e.Path)
	if err != nil {
		return err
	}
	fileInfo, err := root.Stat(p)
	if errors.Is(err, os.ErrNotExist) {
		return root.MkdirAll(p, 0o755)
	}
	if err != nil {
		return err
	}
	if !fileInfo.IsDir() {
		return fmt.Errorf("%s exists and is not a directory", fileInfo.Name())
	}
	return nil
}

func (e *actionEnsureDir) Run(state *State) (any, error) {
	return nil, e.run(state)
}

func init() {
	registerAtom("ensure_dir", func() Action {
		return &actionEnsureDir{}
	})
}
