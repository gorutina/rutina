// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package actions

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
	. "github.com/gorutina/rutina/values"
	. "github.com/gorutina/rutina/yamldata"
)

// Atom edit opens text in the editor specified by the "EDITOR" environment
// variable. If this variable is not set, nano is used. The text is stored in a
// temporary file. After editing, the atom returns the updated text and deletes
// the file.
type actionEdit struct {
	Text      *StringExpression `yaml:"text"`
	Extension *StringExpression `yaml:"ext,optional"`
}

func (actionEdit) MetaExamples() []string {
	return []string{`
# Default editor specified by EDITOR environment variable will open...
- var: BakeryGoods
  edit:
    text: |
      * 4 pretzels
      * 1 loaf of bread
      * 2 cinnamon rolls
    ext: md # Markdown (default)

- print: "${{ vars.BakeryGoods }}" # Prints changes to the list above
`}
}

func (l *actionEdit) UnmarshalYAML(ctx context.Context, unmarshal func(any) error) error {
	type A actionEdit
	return UnmarshalFlat[StringExpression](ctx, unmarshal, "edit", "text", (*A)(l))
}

func (l actionEdit) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.HasProp("edit", MappingWithFreeForm(&l.Text, state,
		rayo.ReflectsFieldsOn(l, state),
	))
}

func (l *actionEdit) run(state *State) (string, error) {
	text, err := Eval(l.Text, state)
	if err != nil {
		return "", err
	}
	name := "*.md"
	if l.Extension != nil {
		ext, err := Eval(l.Extension, state)
		if err != nil {
			return "", err
		}
		name = fmt.Sprintf("*.%s", ext)
	}
	tmpFile, _ := os.CreateTemp("", name)
	editorCmd, editorArgs := "nano", []string(nil)
	if editorVariable := strings.Fields(os.Getenv("EDITOR")); len(editorVariable) > 0 {
		editorCmd = editorVariable[0]
		editorArgs = editorVariable[1:]
	}
	cmd := exec.Command(editorCmd, append(editorArgs, tmpFile.Name())...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	_ = os.WriteFile(tmpFile.Name(), []byte(text), 0o644)
	if err := cmd.Run(); err != nil {
		return "", err
	}
	content, _ := os.ReadFile(tmpFile.Name())
	_ = os.Remove(tmpFile.Name())
	return string(content), nil
}

func (l *actionEdit) Run(state *State) (any, error) {
	return l.run(state)
}

func init() {
	registerAtom("edit", func() Action {
		return &actionEdit{}
	})
}
