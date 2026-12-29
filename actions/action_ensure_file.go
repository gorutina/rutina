// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package actions

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/gorutina/rutina/actions/filesys"
	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
	. "github.com/gorutina/rutina/yamldata"
)

// Atom ensure_file creates an empty file, including missing parent directories.
//
// If the path already exists, the atom does nothing.
type actionEnsureFile struct {
	Path filesys.PathChoice `yaml:"path"`
}

func (actionEnsureFile) MetaExamples() []string {
	return []string{`
- ensure_file: "entry::config/local.yaml"
`}
}

func (e *actionEnsureFile) UnmarshalYAML(ctx context.Context, unmarshal func(any) error) error {
	type A actionEnsureFile
	return UnmarshalFlat[any](ctx, unmarshal, "ensure_file", "path", (*A)(e))
}

func (e actionEnsureFile) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.HasProp("ensure_file", MappingWithFreeForm(&e.Path, state,
		rayo.ReflectsFieldsOn(e, state),
	))
}

func (e *actionEnsureFile) run(state *State) error {
	root, p, err := filesys.OpenRoot(state, &e.Path)
	if err != nil {
		return err
	}
	_, err = root.Stat(p)
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	err = root.MkdirAll(filepath.Dir(p), 0o755)
	if err != nil {
		return err
	}
	f, err := root.OpenFile(p, os.O_RDWR|os.O_CREATE, 0o666)
	if err != nil {
		return err
	}
	err = f.Sync()
	if err != nil {
		return err
	}
	f.Close()
	return nil
}

func (e *actionEnsureFile) Run(state *State) (any, error) {
	return nil, e.run(state)
}

func init() {
	registerAtom("ensure_file", func() Action {
		return &actionEnsureFile{}
	})
}
