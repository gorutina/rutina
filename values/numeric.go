// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package values

import (
	"time"

	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
)

type Numeric struct{}

func (Numeric) RayoSchema(*rayo.SchemaState) *rayo.Schema {
	return rayo.Number()
}

type Duration struct{}

func (Duration) RayoSchema(*rayo.SchemaState) *rayo.Schema {
	return rayo.Type(rayo.NumberType | rayo.StringType)
}

type NumberExpression struct {
	Expression[Numeric]
}

func (n *NumberExpression) eval(state *State) (any, error) {
	v, err := n.Expression.eval(state)
	if err != nil {
		return nil, err
	}
	if n, isInt := v.(int); isInt {
		return float64(n), nil
	}
	return v.(float64), nil
}

func (*NumberExpression) getZeroValue() float64 {
	return 0
}

type durationMatcher struct {
	expression *Expression[Duration]
}

func (*durationMatcher) Criteria() string {
	return "duration"
}

func (d *durationMatcher) Match(raw string, node any) (string, bool, error) {
	for _, m := range rayo.SpecifyFromValue(&d.expression).GetCustomMatchers() {
		m, isExpressionMatcher := m.(*ExpressionMatcher)
		if !isExpressionMatcher {
			continue
		}
		m.StaticChecker = func(v any) error {
			if str, isString := v.(string); isString {
				_, err := time.ParseDuration(str)
				return err
			}
			return nil
		}
		return m.Match(raw, node)
	}
	return raw, true, nil
}

type DurationExpression struct {
	Expression[Duration]
}

func (d DurationExpression) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.SchemaOfType[Duration](state).Which(
		rayo.HasScalarMatchers(&durationMatcher{expression: &d.Expression}),
	)
}

func (d *DurationExpression) eval(state *State) (any, error) {
	v, err := d.Expression.eval(state)
	if err != nil {
		return nil, err
	}
	switch v := v.(type) {
	case int:
		return time.Duration(v) * time.Second, nil
	case float64:
		return time.Duration(v * float64(time.Second)), nil
	case string:
		return time.ParseDuration(v)
	default:
		panic("impossible")
	}
}

func (*DurationExpression) getZeroValue() time.Duration {
	return 0
}
