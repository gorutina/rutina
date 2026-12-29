// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package values

import (
	"context"
	"reflect"

	"github.com/goccy/go-yaml/ast"
	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
)

type SliceDynamic[_ any] struct {
	node     ast.Node
	lazyEval lazyEvaluator
}

func (s SliceDynamic[T]) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.Which(
		rayo.HasType(rayo.SequenceType|rayo.StringType|rayo.NullType),
		rayo.HasScalarMatchers(&ExpressionMatcher{
			Direct:     true,
			SchemaType: rayo.SequenceType,
		}),
		rayo.HasItems(rayo.SchemaOfType[T](state).Which(
			func(s *rayo.Schema, input rayo.SchemaOptionInput) {
				t := rayo.SpecifyFromSchema(s).GetType()
				rayo.Group(
					rayo.HasType(t|rayo.StringType),
					rayo.HasScalarMatchers(&ExpressionMatcher{SchemaType: t}),
				)(s, input)
			},
		)),
	)
}

func unmarshalSliceLike[T any](ctx context.Context, unmarshal func(any) error, cache *lazyEvaluator) (any, error) {
	var nodes []ast.Node
	err := unmarshal(&nodes)
	if err != nil {
		return nil, err
	}
	val := make([]T, len(nodes))
	for idx, n := range nodes {
		if n == nil {
			var zero T
			val[idx] = zero
			continue
		}
		err := evalFromNode(ctx, NewExpression[T], n, cache, func(v any) {
			var zero T
			if c, isContained := any(zero).(Contained); isContained {
				v = c.withValue(v)
			}
			val[idx] = v.(T)
		})
		if err != nil {
			return nil, err
		}
	}
	return val, nil
}

func (s *SliceDynamic[T]) UnmarshalYAML(ctx context.Context, unmarshal func(any) error) error {
	err := unmarshal(&s.node)
	if err != nil {
		return err
	}
	s.lazyEval.init()
	v, err := unmarshalSliceLike[T](ctx, unmarshal, &s.lazyEval)
	if err == nil {
		s.lazyEval.val = v
		return nil
	}
	return evalFromNode(ctx, NewDirectExpression[[]T], s.node, &s.lazyEval, func(v any) {
		switch v := v.(type) {
		case []any:
			val := make([]T, 0, len(v))
			for _, item := range v {
				if item == nil {
					var zero T
					val = append(val, zero)
					continue
				}
				val = append(val, item.(T))
			}
			s.lazyEval.val = val
		case []T:
			s.lazyEval.val = v
		default:
			rv := reflect.ValueOf(v)
			rs := reflect.MakeSlice(reflect.SliceOf(reflect.TypeFor[T]()), 0, reflect.ValueOf(v).Len())
			for _, item := range rv.Seq2() {
				rs = reflect.Append(rs, item)
			}
			s.lazyEval.val = rs.Interface()
		}
	})
}

func (s *SliceDynamic[_]) eval(state *State) (any, error) {
	return s.lazyEval.populateAll(state)
}

func (*SliceDynamic[T]) getZeroValue() []T {
	return nil
}

func (s *SliceDynamic[_]) getNode() ast.Node {
	return s.node
}
