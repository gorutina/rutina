// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package filesys

import (
	"bytes"
	"io"
	"maps"
	"text/template"

	"github.com/goccy/go-yaml/ast"
	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
	. "github.com/gorutina/rutina/values"
)

var templateFuncsConstructor = func(state *State) template.FuncMap {
	return template.FuncMap{}
}

func CustomizeTemplateFuncsUsing(fn func(state *State) template.FuncMap) {
	templateFuncsConstructor = fn
}

type FileTemplating struct {
	Enabled   *Condition       `yaml:"enabled"`
	Data      *Dynamic[any]    `yaml:"data,optional"`
	ExtraData *MapDynamic[any] `yaml:"extra_data,optional"`
}

func (tg FileTemplating) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.Which(
		rayo.Reflects(&tg, state),
		rayo.HasType(rayo.MappingType|rayo.NullType|rayo.BooleanType|rayo.StringType),
		rayo.HasMappingOptions(
			rayo.HasMutexGroup(rayo.ReferencesProps("data", "extra_data")),
		),
	)
}

func (tg *FileTemplating) UnmarshalYAML(unmarshal func(any) error) error {
	var n ast.Node
	if err := unmarshal(&n); err != nil {
		return err
	}
	switch n.Type() {
	case ast.MappingType:
		type FT FileTemplating
		return unmarshal((*FT)(tg))
	default:
		tg.Enabled = &Condition{}
		return unmarshal(tg.Enabled)
	}
}

func (tg *FileTemplating) prepareData(state *State) (any, error) {
	if tg.Data != nil {
		return Eval(tg.Data, state)
	}
	data := state.ToEnv()
	if tg.ExtraData == nil {
		return data, nil
	}
	extraData, err := Eval(tg.ExtraData, state)
	if err != nil {
		return nil, err
	}
	maps.Copy(data, extraData)
	return data, nil
}

func (tg *FileTemplating) handle(state *State, path string, source io.Reader) (io.Reader, error) {
	if tg == nil {
		return source, nil
	}
	templating, _ := Eval(tg.Enabled, state)
	if !templating {
		return source, nil
	}
	data, err := tg.prepareData(state)
	if err != nil {
		return nil, err
	}
	b, err := io.ReadAll(source)
	if err != nil {
		return nil, err
	}
	t, err := template.New(path).Funcs(templateFuncsConstructor(state)).Parse(string(b))
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	err = t.Execute(&buf, data)
	if err != nil {
		return nil, err
	}
	return &buf, nil
}
