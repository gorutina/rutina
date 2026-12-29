// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package actions

import (
	"errors"

	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
	. "github.com/gorutina/rutina/values"
)

var ErrReturn = errors.New("stop routine and return value")

// Atom return returns a value to the caller and ends the current routine (which
// causes all "defer" constructs to be executed). If the value doesn't matter,
// it can be omitted.
type actionReturn struct {
	Return *Dynamic[any] `yaml:"return"`
}

func (actionReturn) MetaExamples() []string {
	return []string{`
- if: "1 + 1 != 2"
  steps:
    - print: "Arithmetic error"
    - return: false

- print: "Arithemtic still works!"
- return: true
`}
}

func (r actionReturn) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.ReflectsFieldsOn(r, state)
}

func (r *actionReturn) run(state *State) (any, error) {
	if r.Return == nil {
		return nil, ErrReturn
	}
	v, err := Eval(r.Return, state)
	if err != nil {
		return nil, err
	}
	return v, ErrReturn
}

func (r *actionReturn) Run(state *State) (any, error) {
	return r.run(state)
}

func init() {
	registerAtom("return", func() Action {
		return &actionReturn{}
	})
}
