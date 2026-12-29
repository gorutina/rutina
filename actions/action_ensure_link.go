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
	"path/filepath"

	"github.com/google/renameio/v2"
	"github.com/gorutina/rutina/actions/filesys"
	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
	. "github.com/gorutina/rutina/values"
	. "github.com/gorutina/rutina/yamldata"
)

// Atom ensure_link creates a symbolic link at path pointing to to.
//
// Missing parent directories are created. An existing symbolic link is
// replaced. If "path" exists and is not a symbolic link, the atom fails unless
// "force" is true.
type actionEnsureLink struct {
	Path  filesys.PathChoice `yaml:"path"`
	To    *StringExpression  `yaml:"to"`
	Force *Condition         `yaml:"force,optional"`
}

func (actionEnsureLink) MetaExamples() []string {
	return []string{`
- ensure_link:
    path: "entry::bin/tool"
    to: "../lib/tool"
- ensure_link:
    path: "entry::current"
    to: "releases/1.2"
    force: true
`}
}

func (e *actionEnsureLink) UnmarshalYAML(ctx context.Context, unmarshal func(any) error) error {
	type A actionEnsureLink
	return UnmarshalFlat[any](ctx, unmarshal, "ensure_link", "", (*A)(e))
}

func (e actionEnsureLink) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.HasProp("ensure_link", rayo.Mapping(
		rayo.ReflectsFieldsOn(e, state),
	))
}

func (e *actionEnsureLink) run(state *State) error {
	root, p, err := filesys.OpenRoot(state, &e.Path)
	if err != nil {
		return err
	}
	defer root.Close()
	to, err := Eval(e.To, state)
	if err != nil {
		return err
	}
	force, err := EvalOrZero(e.Force, state)
	if err != nil {
		return err
	}
	destInfo, err := root.Lstat(p)
	if errors.Is(err, os.ErrNotExist) {
		err := root.MkdirAll(filepath.Dir(p), 0o755)
		if err != nil {
			return err
		}
		return renameio.SymlinkRoot(root, to, p)
	}
	if err != nil {
		return err
	}
	if !force && destInfo.Mode()&os.ModeSymlink == 0 {
		return fmt.Errorf("%s exists and is not a symbolic link", p)
	}
	return renameio.SymlinkRoot(root, to, p)
}

func (e *actionEnsureLink) Run(state *State) (any, error) {
	return nil, e.run(state)
}

func init() {
	registerAtom("ensure_link", func() Action {
		return &actionEnsureLink{}
	})
}
