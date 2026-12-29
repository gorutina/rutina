// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package values

import "github.com/gorutina/rutina/rayo"

type Contained interface {
	withValue(any) Contained
}

type RecursiveSlice[_ any] struct {
	value any
}

func (s RecursiveSlice[T]) withValue(v any) Contained {
	s.value = v
	return s
}

func (s *RecursiveSlice[T]) CollectValues() []T {
	if typed, isLeaf := s.value.(T); isLeaf {
		return []T{typed}
	}
	allValues := []T{}
	for _, v := range s.value.([]RecursiveSlice[T]) {
		allValues = append(allValues, v.CollectValues()...)
	}
	return allValues
}

func (s RecursiveSlice[T]) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.Circular(func(self *rayo.Schema) *rayo.Schema {
		return rayo.SchemaOfType[T](state).Which(
			rayo.UpdatesType(func(prev rayo.SchemaType) rayo.SchemaType {
				return prev | rayo.StringType | rayo.SequenceType
			}),
			rayo.HasItems(self),
		)
	})
}
