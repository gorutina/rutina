// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package values

import (
	"fmt"
	"sync"
	"weak"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/checker"
	"github.com/expr-lang/expr/compiler"
	"github.com/expr-lang/expr/conf"
	"github.com/expr-lang/expr/parser"
	"github.com/expr-lang/expr/vm"
	. "github.com/gorutina/rutina/states"
)

func processTemplate(state *State, original, decoded string) (any, error) {
	output := any("")
	lexer, err := NewTemplateLexer(original, decoded)
	if err != nil {
		return nil, err
	}
	for {
		tk := lexer.Next()
		if tk == nil {
			break
		}
		switch tk.Type {
		case TemplateStatic:
			output = fmt.Sprint(output) + tk.Value
		case TemplateExpression:
			v, err := evalExpression(tk.Value, state)
			if err != nil {
				return nil, err
			}
			if output == "" {
				output = v
				continue
			}
			output = fmt.Sprint(output) + fmt.Sprint(v)
		}
	}
	return output, nil
}

var (
	compiledExpressionsCache sync.Map
	exprCustomization        func(state *State) expr.Option
)

func CustomizeExprUsing(fn func(state *State) expr.Option) {
	exprCustomization = fn
}

func parseCheckExpression(e string, state *State) (*parser.Tree, *conf.Config, error) {
	config := conf.CreateNew()
	if exprCustomization != nil {
		exprCustomization(state)(config)
	}
	tree, err := checker.ParseCheck(e, config)
	return tree, config, err
}

func evalExpression(e string, state *State) (any, error) {
	env := state.ToEnv()
	if ptr, ok := compiledExpressionsCache.Load(e); ok {
		if program := ptr.(weak.Pointer[vm.Program]).Value(); program != nil {
			return expr.Run(program, env)
		}
	}
	tree, config, err := parseCheckExpression(e, state)
	if err != nil {
		return nil, err
	}
	program, err := compiler.Compile(tree, config)
	if err != nil {
		return nil, err
	}
	compiledExpressionsCache.Store(e, weak.Make(program))
	return expr.Run(program, env)
}
