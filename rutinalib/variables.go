// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package rutinalib

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/goccy/go-yaml/ast"
	"github.com/gorutina/rutina/rayo"
	rayomicro "github.com/gorutina/rutina/rayo/micro"
	. "github.com/gorutina/rutina/values"
)

type VariableType string

const (
	VariableTypeRaw        VariableType = "raw"
	VariableTypeJSON       VariableType = "json"
	VariableTypeBool       VariableType = "bool"
	VariableTypeCount      VariableType = "count"
	VariableTypeFloat      VariableType = "float"
	VariableTypeFloatList  VariableType = "float_list"
	VariableTypeInt        VariableType = "int"
	VariableTypeIntList    VariableType = "int_list"
	VariableTypeIntDict    VariableType = "int_dict"
	VariableTypeString     VariableType = "string"
	VariableTypeStringList VariableType = "string_list"
	VariableTypeStringDict VariableType = "string_dict"
)

func (t VariableType) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.Which(rayo.HasType(rayo.StringType), flagTypeEnumOption)
}

var variableTypes = []VariableType{
	VariableTypeRaw,
	VariableTypeJSON,
	VariableTypeBool,
	VariableTypeFloat,
	VariableTypeFloatList,
	VariableTypeInt,
	VariableTypeIntList,
	VariableTypeIntDict,
	VariableTypeString,
	VariableTypeStringList,
	VariableTypeStringDict,
}

var variableSchemas = map[VariableType]*rayo.Schema{
	VariableTypeRaw:        rayo.Any,
	VariableTypeJSON:       rayo.Any,
	VariableTypeBool:       rayo.Boolean(),
	VariableTypeCount:      rayo.Integer(),
	VariableTypeFloat:      rayo.Number(),
	VariableTypeFloatList:  rayo.SequenceOf(rayo.Number()),
	VariableTypeInt:        rayo.Integer(),
	VariableTypeIntList:    rayo.SequenceOf(rayo.Integer()),
	VariableTypeIntDict:    rayo.Mapping(rayo.HasExtraProps(rayo.Integer())),
	VariableTypeString:     rayo.String(),
	VariableTypeStringList: rayo.SequenceOf(rayo.String()),
	VariableTypeStringDict: rayo.Mapping(rayo.HasExtraProps(rayo.String())),
}

var variableTypeEnumOption rayo.SchemaOption

func init() {
	variableChoices := make([]string, 0, len(variableTypes))
	for _, t := range variableTypes {
		variableChoices = append(variableChoices, string(t))
	}
	variableTypeEnumOption = rayo.IsEnum(variableChoices...)
}

type VariableRule struct {
	Type         VariableType `yaml:"type" rayo:"-"`
	Default      any          `yaml:"default" rayo:"-"`
	ImplicitNull bool         `yaml:"implicit_null" rayo:"-"`
}

func (v *VariableRule) variable() *VariableRule {
	return v
}

func (v *VariableRule) UnmarshalYAML(unmarshal func(any) error) error {
	var node ast.Node
	if err := unmarshal(&node); err != nil {
		return err
	}
	if node.Type() == ast.MappingType {
		type V VariableRule
		return unmarshal((*V)(v))
	}
	return unmarshal(&v.Type)
}

func (v *VariableRule) mappingOption(types []VariableType, state *rayo.SchemaState) rayo.MappingOption {
	choices := make([]rayo.ChoicesOption, 0, len(variableSchemas))
	for _, t := range types {
		choices = append(choices, rayo.HasChoice(string(t),
			rayo.HasProp("default", variableSchemas[t], rayo.Optional),
			func(c *rayo.MappingConfig, input rayo.MappingOptionInput) {
				if t == VariableTypeJSON {
					rayo.HasProp("implicit_null", rayo.SchemaOf(&v.ImplicitNull, state), rayo.Optional)(c, input)
				}
			},
		))
	}
	return rayo.Group(
		rayo.ReflectsFieldsOn(v, state),
		rayo.HasDisjunctUnion("type", choices...),
	)
}

func (v VariableRule) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.Which(
		rayo.HasType(rayo.MappingType|rayo.StringType),
		variableTypeEnumOption,
		rayo.HasMappingOptions(
			v.mappingOption(variableTypes, state),
		),
	)
}

type VariableLike interface {
	variable() *VariableRule
}

func checkVariableLike[D VariableLike](k string, defs Mapping[D], entries map[string]any) error {
	for _, name := range slices.Sorted(maps.Keys(defs)) {
		variable := defs[name].variable()
		v, ok := entries[name]
		if ok {
			if uint64Value, isUint64 := v.(uint64); isUint64 {
				v = int(uint64Value)
				entries[name] = v
			}
			schema := rayo.SpecifyFromSchema(variableSchemas[variable.Type])
			validator := rayo.NewValidator(schema, func(err rayo.Error) {
				fmt.Fprintln(os.Stderr, err)
			})
			if !rayomicro.Validate(validator, nil, v) {
				return fmt.Errorf("incorrect value for %s %q", k, name)
			}
			continue
		}
		if variable.Default == nil && (variable.Type > VariableTypeJSON || !variable.ImplicitNull) {
			return fmt.Errorf("%s %q unset", k, name)
		}
		entries[name] = variable.Default
	}
	for _, name := range slices.Sorted(maps.Keys(entries)) {
		_, ok := defs[name]
		if !ok {
			return fmt.Errorf("unknown %s %q", k, name)
		}
	}
	return nil
}

func parseFloat(s string) (float64, error) {
	return strconv.ParseFloat(s, 64)
}

func parseInt(s string) (int, error) {
	v, err := strconv.ParseInt(s, 0, 64)
	return int(v), err
}

func parseString(s string) (string, error) {
	return s, nil
}

func parseList[T any](s string, parse func(string) (T, error)) ([]T, error) {
	ss := strings.Split(s, ",")
	out := make([]T, 0, len(ss))
	for _, d := range ss {
		v, err := parse(d)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

func parseDict[T any](s string, parse func(string) (T, error)) (map[string]T, error) {
	ss := strings.Split(s, ",")
	out := make(map[string]T, len(ss))
	for _, pair := range ss {
		kv := strings.SplitN(pair, "=", 2)
		if len(kv) != 2 {
			return nil, fmt.Errorf("%s must be formatted as key=value", pair)
		}
		v, err := parse(kv[1])
		if err != nil {
			return nil, err
		}
		out[kv[0]] = v
	}
	return out, nil
}

func ParseVariable(s string, t VariableType) (any, error) {
	switch t {
	case VariableTypeJSON:
		var v any
		err := json.Unmarshal([]byte(s), &v)
		return v, err
	case VariableTypeBool:
		return strconv.ParseBool(s)
	case VariableTypeFloat:
		return parseFloat(s)
	case VariableTypeFloatList:
		return parseList(s, parseFloat)
	case VariableTypeInt:
		return parseInt(s)
	case VariableTypeIntList:
		return parseList(s, parseInt)
	case VariableTypeIntDict:
		return parseDict(s, parseInt)
	case VariableTypeRaw, VariableTypeString:
		return parseString(s)
	case VariableTypeStringList:
		return parseList(s, parseString)
	case VariableTypeStringDict:
		return parseDict(s, parseString)
	default:
		panic("impossible")
	}
}
