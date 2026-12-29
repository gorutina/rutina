// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package values

import (
	"context"

	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/ast"
	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
)

type Dynamic[_ any] struct {
	lazyEval lazyEvaluator
	node     ast.Node
}

func (d Dynamic[T]) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.SchemaOfType[T](state).Which(
		func(s *rayo.Schema, input rayo.SchemaOptionInput) {
			t := rayo.SpecifyFromSchema(s).GetType()
			rayo.Group(
				rayo.HasType(t|rayo.StringType),
				rayo.HasScalarMatchers(&ExpressionMatcher{SchemaType: t}),
			)(s, input)
		},
	)
}

func (d *Dynamic[_]) UnmarshalYAML(ctx context.Context, unmarshal func(any) error) error {
	err := unmarshal(&d.node)
	if err != nil {
		return err
	}
	return evalFromNode(ctx, NewExpression[any], d.node, d.lazyEval.init(), func(v any) {
		d.lazyEval.val = v
	})
}

func (d *Dynamic[_]) eval(state *State) (any, error) {
	return d.lazyEval.populateAll(state)
}

func (*Dynamic[T]) getZeroValue() T {
	var zero T
	return zero
}

func (d *Dynamic[_]) getNode() ast.Node {
	return d.node
}

func evalFromNode[T any, E EvaluableGeneric[T]](ctx context.Context, newEval func(ast.Node, string) E, n ast.Node, l *lazyEvaluator, setter func(any)) error {
	dec := ctx.Value("decoder").(*yaml.Decoder)
	unmarshal := func(ptr any) error {
		return dec.DecodeFromNodeContext(ctx, n, ptr)
	}
	if t := n.Type(); t == ast.LiteralType || t == ast.StringType {
		var str string
		if err := unmarshal(&str); err == nil {
			l.add(newEval(n, str), n, rayo.SpecifyFromType[T], setter)
			return nil
		}
	}
	if v, err := unmarshalSliceLike[T](ctx, unmarshal, l); err == nil {
		setter(v)
		return nil
	}
	if v, err := unmarshalMapLike[T](ctx, unmarshal, l); err == nil {
		setter(v)
		return nil
	}
	var v T
	if err := unmarshal(&v); err != nil {
		return err
	}
	setter(v)
	return nil
}
