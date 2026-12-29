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
)

type OrderedMap[T any] []MapItem[T]

type MapItem[T any] struct {
	key   string
	value *T
}

func (i *MapItem[_]) Key() string {
	return i.key
}

func (i *MapItem[T]) Value() *T {
	return i.value
}

func (OrderedMap[T]) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.Mapping(
		rayo.HasExtraProps(rayo.SchemaOfType[T](state)),
	)
}

func (m *OrderedMap[T]) UnmarshalYAML(ctx context.Context, unmarshal func(any) error) error {
	var n ast.MappingNode
	if err := unmarshal(&n); err != nil {
		return err
	}
	*m = make([]MapItem[T], 0, len(n.Values))
	dec := ctx.Value("decoder").(*yaml.Decoder)
	for _, keyValue := range n.Values {
		var i MapItem[T]
		if err := dec.DecodeFromNodeContext(ctx, keyValue.Key, &i.key); err != nil {
			return err
		}
		i.value = new(T)
		if err := dec.DecodeFromNodeContext(ctx, keyValue.Value, i.value); err != nil {
			return err
		}
		*m = append(*m, i)
	}
	return nil
}
