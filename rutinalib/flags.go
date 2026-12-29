// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package rutinalib

import (
	"reflect"

	"github.com/goccy/go-yaml/ast"
	"github.com/gorutina/rutina/rayo"
)

var flagTypes = []VariableType{
	VariableTypeRaw,
	VariableTypeJSON,
	VariableTypeBool,
	VariableTypeCount,
	VariableTypeFloat,
	VariableTypeFloatList,
	VariableTypeInt,
	VariableTypeIntList,
	VariableTypeIntDict,
	VariableTypeString,
	VariableTypeStringList,
	VariableTypeStringDict,
}

var flagTypeEnumOption rayo.SchemaOption

func init() {
	flagChoices := make([]string, 0, len(flagTypes))
	for _, t := range flagTypes {
		flagChoices = append(flagChoices, string(t))
	}
	flagTypeEnumOption = rayo.IsEnum(flagChoices...)
}

type FlagDefinition struct {
	Variable  VariableRule `yaml:",inline" rayo:"-"`
	CLIName   string       `yaml:"cli_name,optional"`
	Shorthand string       `yaml:"shorthand,optional"`
	Usage     string       `yaml:"usage,optional"`
}

func (d *FlagDefinition) variable() *VariableRule {
	return &d.Variable
}

func (d *FlagDefinition) UnmarshalYAML(unmarshal func(any) error) error {
	var node ast.Node
	if err := unmarshal(&node); err != nil {
		return err
	}
	if node.Type() == ast.MappingType {
		type D FlagDefinition
		return unmarshal((*D)(d))
	}
	return unmarshal(&d.Variable.Type)
}

func (d FlagDefinition) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.Which(
		rayo.HasType(rayo.MappingType|rayo.StringType),
		flagTypeEnumOption,
		rayo.HasMappingOptions(
			d.Variable.mappingOption(flagTypes, state),
			rayo.ReflectsFieldsOn(d, state),
		),
	)
}

func DefineFlag[T any](fn func(string, string, T, string) *T, name string, d *FlagDefinition) *T {
	var v T
	if d.Variable.Default != nil {
		raw := d.Variable.Default
		if uint64Default, isUint64 := raw.(uint64); isUint64 {
			return fn(name, d.Shorthand, any(int(uint64Default)).(T), d.Usage)
		}
		rv := reflect.ValueOf(raw)
		if rv.Kind() == reflect.Slice {
			targetType := reflect.TypeOf(v)
			newSlice := reflect.MakeSlice(targetType, rv.Len(), rv.Cap())
			for idx := range rv.Len() {
				newSlice.Index(idx).Set(rv.Index(idx).Elem())
			}
			return fn(name, d.Shorthand, newSlice.Interface().(T), d.Usage)
		}
		v = raw.(T)
	}
	return fn(name, d.Shorthand, v, d.Usage)
}
