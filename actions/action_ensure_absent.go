// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package actions

import (
	"context"
	"io/fs"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/gorutina/rutina/actions/filesys"
	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
	. "github.com/gorutina/rutina/values"
	. "github.com/gorutina/rutina/yamldata"
)

// Atom ensure_absent removes a file or directory.
//
// Without "exact", "path" is a doublestar glob. A match is removed when
// "filter" is true; "filter" sees "path" and "isDir". "exact" and "filter"
// exclude each other. With "exact", the path itself is removed.
type actionEnsureAbsent struct {
	Path   filesys.PathChoice `yaml:"path"`
	Exact  *Condition         `yaml:"exact,optional"`
	Filter *Condition         `yaml:"filter,optional"`
}

func (actionEnsureAbsent) MetaExamples() []string {
	return []string{`
- ensure_absent: "entry::tmp/cache.txt"
- ensure_absent:
    path: "entry::**/*.log"
    filter: "not isDir"
`}
}

func (r *actionEnsureAbsent) UnmarshalYAML(ctx context.Context, unmarshal func(any) error) error {
	type A actionEnsureAbsent
	return UnmarshalFlat[filesys.PathChoice](ctx, unmarshal, "ensure_absent", "path", (*A)(r))
}

func (r actionEnsureAbsent) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.HasProp("ensure_absent", MappingWithFreeForm(&r.Path, state, rayo.Group(
		rayo.ReflectsFieldsOn(r, state),
		rayo.HasMutexGroup(rayo.ReferencesProps("exact", "filter")),
	)))
}

func (r *actionEnsureAbsent) run(state *State) error {
	exact, err := EvalOrZero(r.Exact, state)
	if err != nil {
		return err
	}
	root, p, err := filesys.OpenRoot(state, &r.Path)
	if err != nil {
		return err
	}
	if exact {
		return root.RemoveAll(p)
	}
	return doublestar.GlobWalk(root.FS(), p, func(path string, d fs.DirEntry) error {
		filter, err := EvalOrStatic(r.Filter, true, state.With("path", path).With("isDir", d.IsDir()))
		if err != nil {
			return err
		}
		if !filter {
			return nil
		}
		return root.RemoveAll(p)
	})
}

func (r *actionEnsureAbsent) Run(state *State) (any, error) {
	return nil, r.run(state)
}

func init() {
	registerAtom("ensure_absent", func() Action {
		return &actionEnsureAbsent{}
	})
}
