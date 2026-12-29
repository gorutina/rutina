// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package rutinalib

import (
	"context"
	"strings"

	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/ast"
	"github.com/gorutina/rutina/actions"
	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
	. "github.com/gorutina/rutina/values"
)

type Namespace struct {
	dir                string
	activeLayers       []string
	scannedLayers      map[string]*Namespace
	runtimeVariables   map[string]any `yaml:"-"`
	runtimeMetaProps   map[string]any `yaml:"-"`
	metaResolving      map[string]struct{}
	resolvedVariables  map[string]any
	variablesResolving map[string]struct{}
	childNamespaces    map[string]*Namespace
	Commands           map[string]struct{}          `yaml:"-"`
	Layer              string                       `yaml:"layer,optional"`
	Includes           Mapping[*Include]            `yaml:"namespaces,optional"`
	Meta               Mapping[*Dynamic[any]]       `yaml:",inline" rayo:"-"`
	Variables          Mapping[*Dynamic[any]]       `yaml:"vars,optional"`
	VariableRules      Mapping[*VariableRule]       `yaml:"var_rules,optional"`
	Macros             Mapping[*MacroDefinition]    `yaml:"macros,optional"`
	Routines           Routines                     `yaml:"routines,optional"`
	Styles             Mapping[*actions.Stylesheet] `yaml:"styles,optional"`
}

func (n *Namespace) UnmarshalYAML(unmarshal func(any) error) error {
	type N Namespace
	err := unmarshal((*N)(n))
	if err != nil {
		return err
	}
	for name := range n.Meta {
		if !isMetaID(name) {
			delete(n.Meta, name)
		}
	}
	return nil
}

func (n Namespace) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.Which(
		rayo.Reflects(&n, state),
		rayo.HasType(rayo.MappingType|rayo.NullType),
		rayo.HasMappingOptions(
			rayo.HasProp("$schema", rayo.Any, rayo.Optional),
			rayo.HasDynamicProps(rayo.NewScalarMatchFunc("meta property", func(name string, nodeOrValue any) (string, bool, error) {
				return name, isMetaID(name), nil
			}),
				rayo.Which(
					rayo.HasType(rayo.AnyType),
					rayo.HasScalarMatchers(&ExpressionMatcher{SchemaType: rayo.AnyType}),
					rayo.HasMappingOptions(rayo.HasExtraProps(rayo.Any)),
				),
			),
		),
	)
}

func NewNamespace(dir string) *Namespace {
	return &Namespace{
		dir:                dir,
		runtimeVariables:   map[string]any{},
		runtimeMetaProps:   map[string]any{},
		metaResolving:      map[string]struct{}{},
		resolvedVariables:  map[string]any{},
		variablesResolving: map[string]struct{}{},
		childNamespaces:    map[string]*Namespace{},
		Commands:           map[string]struct{}{},
		Includes:           Mapping[*Include]{},
		Meta:               Mapping[*Dynamic[any]]{},
		Variables:          Mapping[*Dynamic[any]]{},
		VariableRules:      Mapping[*VariableRule]{},
		Macros:             Mapping[*MacroDefinition]{},
		Routines:           Routines{},
		Styles:             Mapping[*actions.Stylesheet]{},
	}
}

type Include struct {
	Source          *StringExpression     `yaml:"source"`
	Commands        *Condition            `yaml:"commands,optional"`
	FlattenRoutines *Condition            `yaml:"flatten_routines,optional"`
	Variables       *MapDynamic[any]      `yaml:"vars,optional"`
	Layers          *SliceDynamic[string] `yaml:"layers,optional"`
}

func (i Include) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.Which(
		rayo.HasType(rayo.MappingType|rayo.StringType),
		rayo.HasMappingOptions(rayo.ReflectsFieldsOn(i, state)),
	)
}

func (i *Include) UnmarshalYAML(unmarshal func(any) error) error {
	var n ast.Node
	if err := unmarshal(&n); err != nil {
		return err
	}
	switch n.Type() {
	case ast.MappingType:
		type I Include
		return unmarshal((*I)(i))
	default:
		return unmarshal(&i.Source)
	}
}

type MacroDefinition struct {
	Params  Sequence[string]       `yaml:"params,optional"`
	Value   *Dynamic[any]          `yaml:"value"`
	Compute *DirectExpression[any] `yaml:"compute"`
}

func (m MacroDefinition) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	dependentParams := rayo.WithDependent(
		rayo.HasProp("params", rayo.SchemaOf(&m.Params, state), rayo.Optional),
	)
	return rayo.Which(
		rayo.Reflects(&m, state),
		rayo.HasMappingOptions(
			rayo.HasMutexGroup(
				rayo.ConfiguresProp("value", dependentParams),
				rayo.ConfiguresProp("compute", dependentParams),
			),
		),
	)
}

func (m *MacroDefinition) Execute(state *State, params ...any) (any, error) {
	e := Evaluable(m.Value)
	if m.Compute != nil {
		e = m.Compute
	}
	for idx, value := range params {
		if idx == len(m.Params) {
			break
		}
		name := m.Params[idx]
		if n, found := strings.CutPrefix(name, "..."); found {
			state = state.With(n, params[idx:])
			break
		}
		state = state.With(name, value)
	}
	return EvalInterface(e, state)
}

type Routine struct {
	namespace     *Namespace
	Aliases       Sequence[string]         `yaml:"aliases,optional"`
	Description   string                   `yaml:"-"`
	Flags         Mapping[*FlagDefinition] `yaml:"flags,optional"`
	ActionSteps   `yaml:",inline"`
	ActionOptions `yaml:",inline"`
}

func (r Routine) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.Which(
		rayo.HasType(rayo.MappingType|rayo.NullType),
		rayo.HasMappingOptions(
			rayo.ReflectsFieldsOn(r, state),
		),
	)
}

type Routines map[string]*Routine

func (r Routines) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.Which(
		rayo.HasType(rayo.MappingType|rayo.NullType),
		rayo.HasMappingOptions(
			rayo.HasExtraProps(rayo.SchemaOfType[Routine](state)),
		),
	)
}

func (r Routines) UnmarshalYAML(ctx context.Context, unmarshal func(any) error) error {
	var routines rayo.Node[map[string]*Routine]
	if err := unmarshal(&routines); err != nil {
		return err
	}
	m := routines.Value()
	if m == nil {
		return nil
	}
	for name, routine := range m {
		if routine == nil {
			routine = &Routine{}
		}
		r[name] = routine
	}
	if node, ok := routines.YAMLNode().(*ast.MappingNode); ok {
		dec := ctx.Value("decoder").(*yaml.Decoder)
		for _, value := range node.Values {
			var comments []string
			commentGroup := value.GetComment()
			if commentGroup == nil {
				continue
			}
			var key string
			if err := dec.DecodeFromNodeContext(ctx, value.Key, &key); err != nil {
				continue
			}
			var lastLine int
			for _, c := range commentGroup.Comments {
				value := strings.TrimPrefix(c.Token.Value, " ")
				if c.Token.Position.Line == lastLine+1 {
					comments = append(comments, value)
				} else {
					comments = []string{value}
				}
				lastLine = c.Token.Position.Line
			}
			if len(comments) != 0 && lastLine == value.GetToken().Position.Line-1 {
				r[key].Description = strings.Join(comments, "\n")
			}
		}
	}
	return nil
}
