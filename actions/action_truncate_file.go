// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package actions

import (
	"context"
	"os"

	"github.com/gorutina/rutina/actions/filesys"
	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
	. "github.com/gorutina/rutina/yamldata"
)

// Atom truncate_file removes the contents of an existing file.
type actionTruncateFile struct {
	Path filesys.PathChoice `yaml:"path"`
}

func (actionTruncateFile) MetaExamples() []string {
	return []string{`
- truncate_file: "entry::logs/app.log"
`}
}

func (t *actionTruncateFile) UnmarshalYAML(ctx context.Context, unmarshal func(any) error) error {
	type A actionTruncateFile
	return UnmarshalFlat[filesys.PathChoice](ctx, unmarshal, "truncate_file", "path", (*A)(t))
}

func (t actionTruncateFile) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.HasProp("truncate_file", MappingWithFreeForm(&t.Path, state,
		rayo.ReflectsFieldsOn(t, state),
	))
}

func (t *actionTruncateFile) run(state *State) error {
	root, p, err := filesys.OpenRoot(state, &t.Path)
	if err != nil {
		return err
	}
	targetFile, err := root.OpenFile(p, os.O_WRONLY|os.O_TRUNC, 0o666)
	if err != nil {
		return err
	}
	err = targetFile.Sync()
	if err != nil {
		return err
	}
	targetFile.Close()
	return nil
}

func (t *actionTruncateFile) Run(state *State) (any, error) {
	return nil, t.run(state)
}

func init() {
	registerAtom("truncate_file", func() Action {
		return &actionTruncateFile{}
	})
}
