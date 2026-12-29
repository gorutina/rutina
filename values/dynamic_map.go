// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package values

import (
	"context"

	"github.com/goccy/go-yaml/ast"
	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
)

type MapDynamic[_ any] struct {
	node     ast.Node
	lazyEval lazyEvaluator
}

func (m MapDynamic[T]) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.Which(
		rayo.HasType(rayo.MappingType|rayo.StringType|rayo.NullType),
		rayo.HasScalarMatchers(&ExpressionMatcher{
			Direct:     true,
			SchemaType: rayo.MappingType,
		}),
		rayo.HasMappingOptions(
			rayo.HasExtraProps(rayo.SchemaOfType[T](state).Which(
				func(s *rayo.Schema, input rayo.SchemaOptionInput) {
					t := rayo.SpecifyFromSchema(s).GetType()
					rayo.Group(
						rayo.HasType(t|rayo.StringType),
						rayo.HasScalarMatchers(&ExpressionMatcher{SchemaType: t}),
					)(s, input)
				},
			)),
		),
	)
}

func unmarshalMapLike[T any](ctx context.Context, unmarshal func(any) error, l *lazyEvaluator) (any, error) {
	var nodes map[string]ast.Node
	err := unmarshal(&nodes)
	if err != nil {
		return nil, err
	}
	val := map[string]T{}
	for key, n := range nodes {
		if n == nil {
			var zero T
			val[key] = zero
			continue
		}
		err := evalFromNode(ctx, NewExpression[T], n, l, func(v any) {
			var zero T
			if c, isContained := any(zero).(Contained); isContained {
				v = c.withValue(v)
			}
			val[key] = v.(T)
		})
		if err != nil {
			return nil, err
		}
	}
	return val, nil
}

func (m *MapDynamic[T]) UnmarshalYAML(ctx context.Context, unmarshal func(any) error) error {
	err := unmarshal(&m.node)
	if err != nil {
		return err
	}
	m.lazyEval.init()
	v, err := unmarshalMapLike[T](ctx, unmarshal, &m.lazyEval)
	if err == nil {
		m.lazyEval.val = v
		return nil
	}
	return evalFromNode(ctx, NewDirectExpression[map[string]T], m.node, &m.lazyEval, func(v any) {
		switch v := v.(type) {
		case map[string]any:
			val := map[string]T{}
			for key, item := range v {
				val[key] = item.(T)
			}
			m.lazyEval.val = val
		case map[string]T:
			m.lazyEval.val = v
		default:
			panic("impossible")
		}
	})
}

func (m *MapDynamic[_]) eval(state *State) (any, error) {
	return m.lazyEval.populateAll(state)
}

func (*MapDynamic[T]) getZeroValue() map[string]T {
	return nil
}

func (m *MapDynamic[_]) getNode() ast.Node {
	return m.node
}
