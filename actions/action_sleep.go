// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package actions

import (
	"context"
	"time"

	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
	. "github.com/gorutina/rutina/values"
	. "github.com/gorutina/rutina/yamldata"
)

// Atom sleep blocks until a specified period of time has elapsed.
//
// A number is interpreted as the number of seconds; a string is interpreted as
// a Go duration string. The latter supports various notations. See the
// documentation of the time package: [time.ParseDuration]
type actionSleep struct {
	Duration     *DurationExpression `yaml:"duration"`
	AbsoluteTime *Condition          `yaml:"absolute_time,optional"`
}

func (actionSleep) MetaExamples() []string {
	return []string{`
- print: "Prints immediately."
- sleep: 2
- print: "Prints two seconds later."
- sleep: 2m30
- print: "Prints 2:30 min after the previous message."
`}
}

func (s *actionSleep) UnmarshalYAML(ctx context.Context, unmarshal func(any) error) error {
	type A actionSleep
	return UnmarshalFlat[DurationExpression](ctx, unmarshal, "sleep", "duration", (*A)(s))
}

func (s actionSleep) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.HasProp("sleep", MappingWithFreeForm(s.Duration, state,
		rayo.ReflectsFieldsOn(s, state),
	))
}

func (s *actionSleep) run(state *State) error {
	sleep, err := Eval(s.Duration, state)
	if err != nil {
		return err
	}
	absoluteTime, err := EvalOrZero(s.AbsoluteTime, state)
	if err != nil {
		return err
	}
	var timer *time.Timer
	if absoluteTime {
		now := time.Now()
		timer = time.NewTimer(now.Truncate(sleep).Add(sleep).Sub(now))
	} else {
		timer = time.NewTimer(sleep)
	}
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-state.Done():
		return context.Cause(state)
	}
	return nil
}

func (s *actionSleep) Run(state *State) (any, error) {
	return nil, s.run(state)
}

func init() {
	registerAtom("sleep", func() Action {
		return &actionSleep{}
	})
}
