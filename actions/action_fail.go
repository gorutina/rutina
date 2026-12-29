// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package actions

import (
	"errors"

	"github.com/goccy/go-yaml/ast"
	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
	. "github.com/gorutina/rutina/values"
)

type throwable struct {
	Message *StringExpression
}

func (t throwable) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.Which(
		rayo.HasType(rayo.MappingType|rayo.StringType),
		rayo.HasMappingOptions(rayo.ReflectsFieldsOn(t, state)),
	)
}

func (t *throwable) UnmarshalYAML(unmarshal func(any) error) error {
	var n ast.Node
	if err := unmarshal(&n); err != nil {
		return err
	}
	switch n.Type() {
	case ast.MappingType:
		type T throwable
		return unmarshal((*T)(t))
	default:
		t.Message = &StringExpression{}
		return unmarshal(t.Message)
	}
}

// Atom fail raises an error with the provided message, which can only be
// handled via the "rescue" option. Otherwise, it causes the app to exit
// (abnormally).
type actionFail struct {
	Fail throwable `yaml:"fail"`
}

func (actionFail) MetaExamples() []string {
	return []string{`
- fail: "Impossible, arithmetic rules apply."
  if: "1 + 1 != 2"
`}
}

func (f actionFail) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.ReflectsFieldsOn(f, state)
}

func (f *actionFail) run(state *State) error {
	message, err := Eval(f.Fail.Message, state)
	if err != nil {
		return err
	}
	return errors.New(message)
}

func (f *actionFail) Run(state *State) (any, error) {
	return nil, f.run(state)
}

func init() {
	registerAtom("fail", func() Action {
		return &actionFail{}
	})
}
