// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package values

import (
	"fmt"
	"testing"

	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/parser"
	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
)

func TestValues(t *testing.T) {
	err := func() error {
		input := []byte(`hello ${{ vars.audience }}
`)
		f, err := parser.ParseBytes(input, 0)
		if err != nil {
			return err
		}
		var e StringExpression
		ok := rayo.Validate(f.Docs[0], rayo.SpecifyFromValue(&e), rayo.ErrorFunc(func(err rayo.Error) {
			fmt.Println(err.GetRange().Start, err)
		}))
		if !ok {
			return nil
		}
		if err := yaml.NodeToValue(f.Docs[0].Body, &e); err != nil {
			return err
		}
		v, err := Eval(&e, NewState(t.Context()).WithRef("audience", "world"))
		if err != nil {
			return err
		}
		fmt.Println(v)
		return nil
	}()
	if err != nil {
		panic(err)
	}
}
