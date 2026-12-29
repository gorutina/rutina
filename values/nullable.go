// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package values

import "github.com/gorutina/rutina/rayo"

type Sequence[T any] []T

func (s Sequence[T]) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.Which(
		rayo.HasType(rayo.SequenceType|rayo.NullType),
		rayo.HasItems(rayo.SchemaOfType[T](state)),
	)
}

type Mapping[T any] map[string]T

func (m Mapping[T]) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.Which(
		rayo.HasType(rayo.MappingType|rayo.NullType),
		rayo.HasMappingOptions(
			rayo.HasExtraProps(rayo.SchemaOfType[T](state)),
		),
	)
}
