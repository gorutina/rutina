// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package rutinalib

import (
	"context"
	"errors"
	"iter"
	"maps"
	"slices"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/goccy/go-yaml"
	"github.com/gorutina/rutina/actions"
	"github.com/gorutina/rutina/actions/filesys"
	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
	. "github.com/gorutina/rutina/values"
	. "github.com/gorutina/rutina/yamldata"
)

type ReduceOptions struct {
	Initial *Dynamic[any] `yaml:"initial"`
	Next    *Dynamic[any] `yaml:"next"`
}

type ActionOptions struct {
	Loop      *SliceDynamic[any]            `yaml:"loop,optional"`
	Matrix    OrderedMap[SliceDynamic[any]] `yaml:"matrix,optional"`
	Reduce    *ReduceOptions                `yaml:"reduce" rayo:"-"`
	Ctx       *MapDynamic[any]              `yaml:"ctx,optional"`
	If        *Condition                    `yaml:"if,optional"`
	Else      Sequence[*CommonStep]         `yaml:"else" rayo:"-"`
	Rescue    Sequence[*CommonStep]         `yaml:"rescue,optional"`
	Needs     filesys.PathChoice            `yaml:"needs,optional"`
	SkippedBy filesys.PathChoice            `yaml:"skipped_by,optional"`
}

func (o ActionOptions) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.Which(
		rayo.HasMappingOptions(
			rayo.ReflectsFieldsOn(o, state),
			rayo.ConfiguresProp("loop", rayo.WithDependent(
				rayo.HasProp("reduce", rayo.SchemaOf(o.Reduce, state), rayo.Optional),
			)),
			rayo.ConfiguresProp("if", rayo.WithDependent(
				rayo.HasProp("else", rayo.SchemaOf(&o.Else, state), rayo.Optional),
			)),
			rayo.HasMutexGroup(
				rayo.ReferencesProps("loop", "matrix"),
			),
		),
	)
}

type ActionBody struct {
	action        actions.Action `yaml:"-"`
	ActionOptions `yaml:",inline"`
}

func (b ActionBody) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.Which(
		rayo.HasMappingOptions(
			rayo.HasMutexGroup(
				ChoicesToMutexOption(commonActions, state, false),
				rayo.HasDynamicProps(
					rayo.NewScalarMatchFunc("routine", func(scalar string, nodeOrValue any) (string, bool, error) {
						return scalar, strings.HasPrefix(scalar, "routines."), nil
					}),
					rayo.SchemaOf(ActionRoutine{}.Flags, state),
				),
			),
			rayo.Inlined(rayo.SchemaOfType[ActionOptions](state)),
		),
	)
}

type CommonStep struct {
	ActionBody ActionBody `yaml:",inline"`
	Var        *string    `yaml:"var,optional"`
}

func unmarshalAction(unmarshal func(any) error) (actions.Action, error) {
	p, err := UnmarshalMutexProp(unmarshal, commonActions)
	if err != nil {
		return nil, err
	}
	if p == nil {
		p := &ActionRoutine{}
		return p, unmarshal(p)
	}
	return p.(actions.Action), nil
}

func (s *CommonStep) UnmarshalYAML(unmarshal func(any) error) error {
	type S CommonStep
	if err := unmarshal((*S)(s)); err != nil {
		return err
	}
	action, err := unmarshalAction(unmarshal)
	if err != nil {
		return err
	}
	s.ActionBody.action = action
	return nil
}

var commonActions = []*Choice[actions.Action]{
	{ID: "steps", Factory: func() actions.Action {
		return &ActionSteps{}
	}},

	{ID: "defer", Factory: func() actions.Action {
		return &ActionDefer{}
	}},

	{ID: "switch", Factory: func() actions.Action {
		return &ActionSwitch{}
	}},
}

func init() {
	for name, factory := range actions.Atoms {
		commonActions = append(commonActions, &Choice[actions.Action]{
			ID:      name,
			Factory: factory,
		})
	}
}

func runSingleAction(action actions.Action, opts *ActionOptions, state *State) (*State, any, error) {
	if opts.Ctx != nil {
		prevCtx, hadCtx := state.Additional("ctx")
		currentCtx, err := Eval(opts.Ctx, state)
		if err != nil {
			return state, nil, err
		}
		actionCtx := map[string]any{}
		if hadCtx {
			maps.Copy(actionCtx, prevCtx.(map[string]any))
		}
		maps.Copy(actionCtx, currentCtx)
		state = state.With("ctx", actionCtx)
	}
	cond, err := EvalOrStatic(opts.If, true, state)
	if err != nil {
		return state, nil, err
	}
	if !cond {
		if opts.Else != nil {
			return runSteps(opts.Else, state)
		}
		return state, nil, nil
	}
	if action == nil {
		return state, nil, err
	}
	for _, c := range [...]struct {
		mustFind   bool
		pathChoice *filesys.PathChoice
	}{
		{true, &opts.Needs},
		{false, &opts.SkippedBy},
	} {
		if c.pathChoice.Path == nil {
			continue
		}
		root, pattern, err := filesys.OpenRoot(state, c.pathChoice)
		if err != nil {
			return state, nil, err
		}
		paths, err := doublestar.Glob(root.FS(), pattern)
		if err != nil && !errors.Is(err, doublestar.ErrPatternNotExist) {
			return state, nil, err
		}
		found := len(paths) != 0
		if found != c.mustFind {
			return state, nil, nil
		}
	}
	result, err := action.Run(state)
	if err != nil && opts.Rescue != nil {
		_, result, err = runSteps(opts.Rescue, state.With("err", map[string]any{
			"message": err.Error(),
		}))
	}
	return state, result, err
}

func runActionsFor[T any](action actions.Action, opts *ActionOptions, items iter.Seq[T], initialState *State, nextState func(*State, T) *State) (*State, any, error) {
	lastState := initialState
	var initial any
	if opts.Reduce != nil {
		var err error
		initial, err = Eval(opts.Reduce.Initial, initialState)
		if err != nil {
			return initialState, nil, err
		}
	}
	lastState = lastState.WithLoop(-1, nil, initial)
	for current := range items {
		state, v, err := runSingleAction(action, opts, nextState(lastState, current))
		if err != nil {
			return state, nil, err
		}
		state = state.With("result", v)
		if opts.Reduce != nil {
			acc, err := Eval(opts.Reduce.Next, state)
			if err != nil {
				return state, nil, err
			}
			state = state.WithAcc(acc)
		}
		lastState = state
	}
	return lastState, lastState.Loop().Acc, nil
}

func runAction(action actions.Action, opts *ActionOptions, state *State) (*State, any, error) {
	if opts.Loop != nil {
		items, err := Eval(opts.Loop, state)
		if err != nil {
			return state, nil, err
		}
		var idx int
		return runActionsFor(action, opts, slices.Values(items), state, func(prev *State, current any) *State {
			s := prev.WithLoop(idx, current, prev.Loop().Acc)
			idx++
			return s
		})
	}
	if opts.Matrix != nil {
		m := make(Matrix[[]any], 0, len(opts.Matrix))
		for _, category := range opts.Matrix {
			columns, err := Eval(category.Value(), state)
			if err != nil {
				return state, nil, err
			}
			m = append(m, &MatrixRow[[]any]{
				Name:    category.Key(),
				Columns: columns,
			})
		}
		return runActionsFor(action, opts, CartesianProduct(m), state, func(s *State, m map[string]any) *State {
			return s.With("matrix", m)
		})
	}
	return runSingleAction(action, opts, state)
}

type ActionRoutine struct {
	Name  string
	Flags *MapDynamic[any]
}

func (r *ActionRoutine) UnmarshalYAML(ctx context.Context, unmarshal func(any) error) error {
	var decoded map[string]yaml.RawMessage
	if err := unmarshal(&decoded); err != nil {
		return err
	}
	for name, raw := range decoded {
		if after, found := strings.CutPrefix(name, "routines."); found {
			r.Name = after
			r.Flags = &MapDynamic[any]{}
			return yaml.UnmarshalContext(ctx, raw, r.Flags)
		}
	}
	panic("impossible")
}

func (r ActionRoutine) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.Inlined(rayo.SchemaOf(r.Flags, state))
}

func (r *ActionRoutine) Run(state *State) (any, error) {
	flags, err := EvalOrFunc(r.Flags, func() map[string]any { return map[string]any{} }, state)
	if err != nil {
		return nil, err
	}
	extra := getExtra(state)
	routine, err := extra.app.prepareRun(r.Name)
	if err != nil {
		return nil, err
	}
	if flags == nil {
		flags = map[string]any{}
	}
	if err := checkVariableLike("flag", routine.Flags, flags); err != nil {
		return nil, err
	}
	v, err := extra.app.run(routine, flags)
	if errors.Is(err, actions.ErrReturn) {
		err = nil
	}
	return v, err
}

func runSteps(steps Sequence[*CommonStep], initialState *State) (*State, any, error) {
	var result any
	state := initialState.WithSubscope()
	for _, step := range steps {
		select {
		case <-state.Done():
			return state, nil, context.Cause(state)
		default:
			current, r, err := runAction(
				step.ActionBody.action,
				&step.ActionBody.ActionOptions,
				state.With("it", result),
			)
			if err != nil {
				return state, r, err
			}
			if step.Var != nil {
				current = current.WithRef(*step.Var, r)
			}
			result, state = r, current
		}
	}
	return state, result, nil
}

type ActionSteps struct {
	Steps Sequence[*CommonStep] `yaml:"steps"`
}

func (s ActionSteps) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.ReflectsFieldsOn(s, state)
}

func (s *ActionSteps) Run(initialState *State) (any, error) {
	_, v, err := runSteps(s.Steps, initialState)
	return v, err
}

type Deferred struct {
	steps        []*CommonStep
	declarations map[string]*any
}

type ActionDefer struct {
	Defer Sequence[*CommonStep] `yaml:"defer"`
}

func (d ActionDefer) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.ReflectsFieldsOn(d, state)
}

func (d *ActionDefer) Run(state *State) (any, error) {
	extra := getExtra(state)
	*extra.deferred = append(*extra.deferred, &Deferred{
		steps:        d.Defer,
		declarations: state.Declarations(),
	})
	return nil, nil
}

type WhenCase struct {
	Case       *Condition `yaml:"case"`
	ActionBody ActionBody `yaml:",inline"`
}

func (w *WhenCase) UnmarshalYAML(unmarshal func(any) error) error {
	type W WhenCase
	if err := unmarshal((*W)(w)); err != nil {
		return err
	}
	action, err := unmarshalAction(unmarshal)
	if err != nil {
		return err
	}
	w.ActionBody.action = action
	return nil
}

type ActionSwitch struct {
	Choices Sequence[*WhenCase]   `yaml:"choices"`
	Default Sequence[*CommonStep] `yaml:"default,optional"`
}

func (s *ActionSwitch) UnmarshalYAML(ctx context.Context, unmarshal func(any) error) error {
	type A ActionSwitch
	return UnmarshalFlat[Sequence[*WhenCase]](ctx, unmarshal, "switch", "choices", (*A)(s))
}

func (s ActionSwitch) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.HasProp("switch", MappingWithFreeForm(&s.Choices, state,
		rayo.ReflectsFieldsOn(s, state),
	))
}

func (s *ActionSwitch) Run(state *State) (any, error) {
	for _, c := range s.Choices {
		cond, err := Eval(c.Case, state)
		if err != nil {
			return nil, err
		}
		if !cond {
			continue
		}
		_, v, err := runAction(c.ActionBody.action, &c.ActionBody.ActionOptions, state)
		return v, err
	}
	if s.Default != nil {
		_, v, err := runSteps(s.Default, state)
		return v, err
	}
	return nil, nil
}
