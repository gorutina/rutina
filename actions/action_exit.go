// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package actions

import (
	"os"

	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
	. "github.com/gorutina/rutina/values"
)

// Atom exit stops execution at this point with the provided status code. Using
// "exit" will prevent any steps inside "defer" from being run.
type actionExit struct {
	Exit *IntExpression `yaml:"exit"`
}

func (actionExit) MetaExamples() []string {
	return []string{`
- routines.routine-which-may-fail: {}
  rescue:
    - print: "Oops: ${{ err.message }}"
    - exit: 1
`}
}

func (e actionExit) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.ReflectsFieldsOn(e, state)
}

func (e *actionExit) run(state *State) error {
	code, err := Eval(e.Exit, state)
	if err != nil {
		return err
	}
	os.Exit(code)
	return nil
}

func (e *actionExit) Run(state *State) (any, error) {
	return nil, e.run(state)
}

func init() {
	registerAtom("exit", func() Action {
		return &actionExit{}
	})
}
