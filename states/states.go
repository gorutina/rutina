// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package states

import (
	"context"
	"errors"
	"maps"
)

type LoopData struct {
	Index int
	Value any
	Acc   any
}

type Macro interface {
	Execute(state *State, params ...any) (any, error)
}

type State struct {
	context.Context
	cancel           context.CancelCauseFunc
	routineDir       string
	entryDir         string
	macros           map[string]Macro
	declarations     map[string]*any
	loop             *LoopData
	meta             map[string]any
	globalVars       map[string]any
	localVars        map[string]any
	additional       map[string]any
	resolving        bool
	resolveMeta      func(*State) error
	resolveVariables func(*State) error
}

func (s *State) Cancel(cause error) {
	if s.cancel != nil {
		s.cancel(cause)
	}
}

func (s *State) CancelFunc(cause string) context.CancelFunc {
	return func() {
		s.Cancel(errors.New(cause))
	}
}

func (s State) WithCancel(cancelCauseFunc context.CancelCauseFunc) *State {
	s.cancel = cancelCauseFunc
	return &s
}

func (s *State) RoutineDir() string {
	return s.routineDir
}

func (s *State) EntryDir() string {
	return s.entryDir
}

func (s *State) Macro(name string) (Macro, bool) {
	if s.macros == nil {
		return nil, false
	}
	m, ok := s.macros[name]
	return m, ok
}

func (s *State) Additional(name string) (any, bool) {
	v, ok := s.additional[name]
	return v, ok
}

func (s *State) Declarations() map[string]*any {
	return s.declarations
}

func (s *State) Loop() LoopData {
	return *s.loop
}

func (s *State) SetResolving(resolving bool) {
	s.resolving = resolving
}

func (s *State) ToEnv() map[string]any {
	env := map[string]any{}
	if s.loop != nil {
		env["loop"] = map[string]any{
			"Index": s.loop.Index,
			"Value": s.loop.Value,
			"Acc":   s.loop.Acc,
		}
	}
	if s.resolving {
		s.resolveMeta(s)
	}
	maps.Copy(env, s.meta)
	variables := map[string]any{}
	if s.resolving {
		s.resolveVariables(s)
	}
	maps.Copy(variables, s.globalVars)
	if s.localVars != nil {
		maps.Copy(variables, s.localVars)
	}
	env["vars"] = variables
	if s.additional != nil {
		maps.Copy(env, s.additional)
	}
	return env
}

func (s State) With(name string, value any) *State {
	additional := map[string]any{}
	maps.Copy(additional, s.additional)
	additional[name] = value
	s.additional = additional
	return &s
}

func (s State) WithMeta(m map[string]any, resolve func(*State) error) *State {
	s.meta = m
	s.resolveMeta = resolve
	return &s
}

func (s State) WithAcc(acc any) *State {
	s.loop.Acc = acc
	return &s
}

func (s State) WithLoop(index int, value any, acc any) *State {
	s.loop = &LoopData{Index: index, Value: value, Acc: acc}
	return &s
}
func (s State) WithGlobalVars(m map[string]any, resolve func(*State) error) *State {
	s.globalVars = m
	s.resolveVariables = resolve
	return &s
}

func (s State) WithLocalVar(name string, value any) *State {
	s.localVars[name] = value
	return &s
}

func (s State) WithMacros(m map[string]Macro) *State {
	s.macros = m
	return &s
}

func (s State) WithRef(name string, value any) *State {
	vars := map[string]any{}
	maps.Copy(vars, s.localVars)
	vars[name] = value
	d := s.declarations[name]
	if d != nil {
		*d = value
	} else {
		s.declarations = maps.Clone(s.declarations)
		s.declarations[name] = &value
	}
	s.localVars = vars
	return &s
}

func (s State) WithSubscope() *State {
	declarations := map[string]*any{}
	for name, ptr := range s.declarations {
		v := *ptr
		declarations[name] = &v
	}
	s.declarations = declarations
	s.localVars = maps.Clone(s.localVars)
	return &s
}

func (s State) WithCtx(ctx context.Context) *State {
	s.Context = ctx
	return &s
}

func (s State) WithDirs(routineDir, entryDir string) *State {
	s.routineDir = routineDir
	s.entryDir = entryDir
	return &s
}

func NewState(ctx context.Context) *State {
	var s State
	s.Context = ctx
	s.declarations = map[string]*any{}
	return &s
}
