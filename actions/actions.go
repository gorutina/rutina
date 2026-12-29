// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package actions

import (
	"errors"

	"github.com/gorutina/rutina/actions/filesys"
	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
	. "github.com/gorutina/rutina/yamldata"
)

type Action interface {
	MappingMixin
	Run(*State) (any, error)
}

type actionBuiltin struct{}

func (actionBuiltin) MappingOption(*rayo.SchemaState) rayo.MappingOption {
	return nil
}

func (actionBuiltin) Run(*State) (any, error) {
	return nil, nil
}

var (
	names     []string
	factories = map[int]func() Action{}
	builtins  = map[int]func() Action{}
)

func registerAtom(name string, factory func() Action) {
	id := len(names)
	names = append(names, name)
	factories[id] = factory
}

func registerBuiltin(name string, factory func() Action) {
	id := len(names)
	names = append(names, name)
	builtins[id] = factory
}

func Atoms(yield func(name string, factory func() Action) bool) {
	for id, name := range names {
		factory, ok := factories[id]
		if !ok {
			continue
		}
		if !yield(name, factory) {
			return
		}
	}
}

func All(yield func(name string, factory func() Action) bool) {
	for id, name := range names {
		factory, ok := factories[id]
		if !ok {
			factory = builtins[id]
		}
		if !yield(name, factory) {
			return
		}
	}
}

var cleanupFuncs = []func() error{
	filesys.Cleanup,
}

// func registerCleanup(fns ...func() error) {
// 	cleanupFuncs = append(cleanupFuncs, fns...)
// }

func Cleanup() error {
	errs := []error{}
	for _, cleanup := range cleanupFuncs {
		if cleanup == nil {
			continue
		}
		err := cleanup()
		if err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
