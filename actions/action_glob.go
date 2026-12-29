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
	"github.com/gorutina/rutina/yamldata"
	. "github.com/gorutina/rutina/yamldata"
)

// Atom glob returns paths matching a doublestar pattern.
//
// "filter" keeps a match when it is true and sees "path" and "isDir". Without a
// filter, every match is returned.
type actionGlob struct {
	Pattern filesys.PathChoice `yaml:"pattern"`
	Filter  *Condition         `yaml:"filter,optional"`
}

func (actionGlob) MetaExamples() []string {
	return []string{`
- glob: "entry::**/*.go"
- print: "${{ it }}"
`}
}

func (g *actionGlob) UnmarshalYAML(ctx context.Context, unmarshal func(any) error) error {
	type A actionGlob
	return UnmarshalFlat[filesys.PathChoice](ctx, unmarshal, "glob", "pattern", (*A)(g))
}

func (g actionGlob) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.HasProp("glob", yamldata.MappingWithFreeForm(&g.Pattern, state,
		rayo.ReflectsFieldsOn(g, state),
	))
}

func (g *actionGlob) run(state *State) ([]string, error) {
	r, glob, err := filesys.OpenRoot(state, &g.Pattern)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	paths := []string{}
	err = doublestar.GlobWalk(r.FS(), glob, func(path string, d fs.DirEntry) error {
		filter, err := EvalOrStatic(g.Filter, true, state.With("path", path).With("isDir", d.IsDir()))
		if err != nil {
			return err
		}
		if filter {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return paths, nil
}

func (g *actionGlob) Run(state *State) (any, error) {
	return g.run(state)
}

func init() {
	registerAtom("glob", func() Action {
		return &actionGlob{}
	})
}
