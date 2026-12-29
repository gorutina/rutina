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

// Atom value decodes any YAML value. Placeholders are evaluated using Expr.
// Unlike "compute", this atom allows mixing with static values. However,
// expressions must always be specified within placeholders.
//
// See the language definition of Expr:
// https://expr-lang.org/docs/language-definition
type actionValue struct {
	Value *Dynamic[any] `yaml:"value"`
}

func (actionValue) MetaExamples() []string {
	return []string{`
- value:
    FirstName: "John"
    LastName: "Doe"
    UserID: "${{ vars.NextID }}"
- print: |-
    Name: ${{ it.FirstName }} ${{ it.LastName }}
    ID:   ${{ it.UserID }}
`}
}

func (v actionValue) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.ReflectsFieldsOn(v, state)
}

func (v *actionValue) run(state *State) (any, error) {
	return EvalOrZero(v.Value, state)
}

func (v *actionValue) Run(state *State) (any, error) {
	return v.run(state)
}

func init() {
	registerAtom("value", func() Action {
		return &actionValue{}
	})
}
