// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package actions

import (
	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
	. "github.com/gorutina/rutina/values"
)

// Atom compute evaluates an expression to access or compute data dynamically.
//
// See the language definition of Expr:
// https://expr-lang.org/docs/language-definition
type actionCompute struct {
	Compute *DirectExpression[any] `yaml:"compute"`
}

func (actionCompute) MetaExamples() []string {
	return []string{`
- compute: "1 + 1"
- print: "Result: ${{ it }}" # Result: 2
`}
}

func (c actionCompute) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.ReflectsFieldsOn(c, state)
}

func (c *actionCompute) run(state *State) (any, error) {
	return EvalOrZero(c.Compute, state)
}

func (c *actionCompute) Run(state *State) (any, error) {
	return c.run(state)
}

func init() {
	registerAtom("compute", func() Action {
		return &actionCompute{}
	})
}
