// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package yamldata

import (
	"context"
	"iter"
	"maps"

	"github.com/go-viper/mapstructure/v2"
	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/ast"
	"github.com/gorutina/rutina/rayo"
)

func UnmarshalDisjunctUnion[T MappingMixin](unmarshal func(any) error, choices []*Choice[T], matchIDs iter.Seq[string]) (any, error) {
	for id := range matchIDs {
		for _, c := range choices {
			if c.ID == id {
				v := c.Factory()
				if err := unmarshal(v); err != nil {
					return nil, err
				}
				return v, nil
			}
		}
	}
	return nil, nil
}

func UnmarshalMutexProp[T MappingMixin](unmarshal func(any) error, choices []*Choice[T]) (any, error) {
	dynamic := map[string]yaml.RawMessage{}
	if err := unmarshal(&dynamic); err != nil {
		return nil, err
	}
	return UnmarshalDisjunctUnion(unmarshal, choices, maps.Keys(dynamic))
}

func SingleValue[T any](v T) iter.Seq[T] {
	return func(yield func(T) bool) {
		yield(v)
	}
}

func ChoicesToMutexOption[T MappingMixin](choices []*Choice[T], state *rayo.SchemaState, optional bool) rayo.MappingOption {
	opts := make([]rayo.MappingOption, 0, len(choices))
	for _, c := range choices {
		opts = append(opts, c.Factory().MappingOption(state))
		if optional {
			opts = append(opts, rayo.ConfiguresProp(c.ID, rayo.Optional))
		}
	}
	return rayo.Group(opts...)
}

func ChoicesToDisjunctUnion[T MappingMixin](tag string, choices []*Choice[T], state *rayo.SchemaState) rayo.MappingOption {
	opts := make([]rayo.ChoicesOption, 0, len(choices))
	for _, c := range choices {
		opts = append(opts, rayo.HasChoice(c.ID, c.Factory().MappingOption(state)))
	}
	return rayo.HasDisjunctUnion(tag, opts...)
}

type MappingMixin interface {
	MappingOption(*rayo.SchemaState) rayo.MappingOption
}

type Choice[T MappingMixin] struct {
	ID      string
	Factory func() T
}

func UnmarshalFlat[T any](ctx context.Context, unmarshal func(any) error, name, freeForm string, v any) error {
	var decoded map[string]yaml.RawMessage
	if err := unmarshal(&decoded); err != nil {
		return err
	}
	target := v
	if freeForm != "" {
		var n ast.Node
		if err := yaml.UnmarshalContext(ctx, decoded[name], &n); err != nil {
			return err
		}
		if n != nil && n.Type() != ast.MappingType {
			m := map[string]any{freeForm: new(T)}
			err := ctx.Value("decoder").(*yaml.Decoder).DecodeFromNodeContext(ctx, n, m[freeForm])
			if err != nil {
				return err
			}
			return mapstructure.Decode(m, v)
		}
	}
	return yaml.UnmarshalContext(ctx, decoded[name], target)
}

func MappingWithFreeForm(shorthandValue any, state *rayo.SchemaState, m rayo.MappingOption) *rayo.Schema {
	return rayo.SchemaOf(shorthandValue, state).Which(
		rayo.UpdatesType(func(prev rayo.SchemaType) rayo.SchemaType {
			return prev | rayo.MappingType
		}),
		rayo.HasMappingOptions(m),
	)
}
