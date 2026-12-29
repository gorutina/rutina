// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package values

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"slices"

	"github.com/expr-lang/expr/file"
	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/ast"
	"github.com/gorutina/rutina/rayo"
	rayomicro "github.com/gorutina/rutina/rayo/micro"
	"github.com/gorutina/rutina/rayo/tokens"
	. "github.com/gorutina/rutina/states"
)

type Evaluable interface {
	eval(*State) (any, error)
	getNode() ast.Node
}

type lazyEvaluator struct {
	val   any
	cache map[Evaluable]*expressionCacheEntry
}

func (l *lazyEvaluator) init() *lazyEvaluator {
	l.cache = map[Evaluable]*expressionCacheEntry{}
	return l
}

func (l *lazyEvaluator) add(e Evaluable, node ast.Node, specGetter func() *rayo.Specification, valueSetter func(any)) {
	l.cache[e] = &expressionCacheEntry{
		node:        node,
		specGetter:  specGetter,
		valueSetter: valueSetter,
	}
}

func (l *lazyEvaluator) populateAll(state *State) (any, error) {
	for e, entry := range l.cache {
		v, err := EvalInterface(e, state)
		if err != nil {
			return nil, err
		}
		if !rayomicro.Validate(rayo.NewValidator(entry.specGetter(), testHandleError), entry.node, v) {
			return nil, errors.New("invalid expression result")
		}
		entry.valueSetter(v)
	}
	return l.val, nil
}

type expressionCacheEntry struct {
	node        ast.Node
	specGetter  func() *rayo.Specification
	valueSetter func(any)
}

type EvaluableGeneric[T any] interface {
	comparable
	Evaluable
	getZeroValue() T
}

type Expression[_ any] struct {
	original *string
	decoded  any
	node     ast.Node
}

type (
	AnyExpression    = Expression[any]
	BoolExpression   = Expression[bool]
	IntExpression    = Expression[int]
	StringExpression = Expression[string]
)

func NewExpression[T any](n ast.Node, decoded string) *Expression[T] {
	if l, isLiteral := n.(*ast.LiteralNode); isLiteral {
		n = l.Value
	}
	return &Expression[T]{
		original: &n.GetToken().Value,
		decoded:  decoded,
		node:     n,
	}
}

type ExpressionMatcher struct {
	Direct        bool
	SchemaType    rayo.SchemaType
	StaticChecker func(v any) error
}

func (m *ExpressionMatcher) Criteria() string {
	if m.Direct {
		return "direct-expression"
	}
	return "expression"
}

func (m *ExpressionMatcher) Match(raw string, node any) (string, bool, error) {
	if m.Direct {
		err := m.parseCheck(&TemplateToken{Type: TemplateExpression, Value: raw})
		return raw, err == nil, err
	}
	lexer, err := NewTemplateLexer(raw, raw)
	if err != nil {
		return raw, false, err
	}
	tks := []*TemplateToken{lexer.Next(), lexer.Next()}
	if tks[0] == nil || tks[0].Type == TemplateStatic && tks[1] == nil {
		var v any
		err = yaml.NodeToValue(node.(ast.Node), &v)
		if err != nil {
			return raw, false, fmt.Errorf("expected %s expression, got static string", m.SchemaType)
		}
		if m.StaticChecker != nil {
			err := m.StaticChecker(v)
			if err != nil {
				return raw, false, err
			}
		}
		if _, isString := v.(string); !isString {
			return raw, true, nil
		}
		if m.SchemaType.Has(rayo.StringType) {
			return raw, true, nil
		}
		return raw, false, fmt.Errorf("expected %s expression, got static string", m.SchemaType)
	}

	// if !m.schemaType.Has(rayo.StringType) {
	tks = append(tks, lexer.Next(), lexer.Next())
	if tks[0].Type != TemplateDelimiterStart ||
		tks[1].Type != TemplateExpression ||
		tks[2].Type != TemplateDelimiterEnd ||
		tks[3] != nil {
		if m.SchemaType.Has(rayo.StringType) {
			if err := m.checkEmbeddedSyntax(tks, lexer); err != nil {
				return raw, false, err
			}
			return raw, true, nil
		}
		return raw, false, fmt.Errorf("not an expression-only template")
	}
	if err := m.parseCheck(tks[1]); err != nil {
		return raw, false, err
	}
	return raw, true, nil
	// }

	// if err := m.parseCheck(tks[1], false); err != nil {
	// 	return raw, false, err
	// }
	// for {
	// 	tk := lexer.Next()
	// 	if tk == nil {
	// 		break
	// 	}
	// 	if err := m.parseCheck(tk, false); err != nil {
	// 		return raw, false, err
	// 	}
	// }
	// return raw, true, nil
}

func (m *ExpressionMatcher) checkEmbeddedSyntax(tks []*TemplateToken, lexer *TemplateLexer) error {
	for _, tk := range tks {
		if err := syntaxCheck(tk); err != nil {
			return err
		}
	}
	for tk := lexer.Next(); tk != nil; tk = lexer.Next() {
		if err := syntaxCheck(tk); err != nil {
			return err
		}
	}
	return nil
}

func syntaxCheck(tk *TemplateToken) error {
	if tk == nil || tk.Type != TemplateExpression {
		return nil
	}
	_, _, err := parseCheckExpression(tk.Value, nil)
	if err != nil {
		return errors.New(err.(*file.Error).Message)
	}
	return nil
}

func (m *ExpressionMatcher) parseCheck(tk *TemplateToken) error {
	if tk.Type != TemplateExpression {
		return nil
	}
	tree, config, err := parseCheckExpression(tk.Value, nil)
	if err != nil {
		return errors.New(err.(*file.Error).Message)
	}
	if m.SchemaType == rayo.AnyType {
		return nil
	}
	nature := tree.Node.Nature()
	if nature.IsUnknown(&config.NtCache) {
		return nil
	}
	var kind reflect.Kind
	if !nature.Nil {
		kind = nature.Type.Kind()
	}
	actual := rayomicro.ReflectToSchemaType(kind)
	if slices.Contains(m.SchemaType.ToFlagSlice(), actual) {
		return nil
	}
	str := "<nil>"
	if !nature.Nil {
		str = nature.String()
	}
	return fmt.Errorf("%s constraint not met by %s", m.SchemaType, str)
}

func (e Expression[T]) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.SchemaOfType[T](state).Which(
		rayo.HasName("Expression"),
		func(s *rayo.Schema, input rayo.SchemaOptionInput) {
			t := rayo.SpecifyFromSchema(s).GetType()
			rayo.Group(
				rayo.HasType(t|rayo.StringType),
				rayo.HasScalarMatchers(&ExpressionMatcher{SchemaType: t}),
			)(s, input)
		},
	)
}

func (e *Expression[_]) UnmarshalYAML(unmarshal func(any) error) error {
	if err := unmarshal(&e.node); err != nil {
		return err
	}
	if n, isLiteral := e.node.(*ast.LiteralNode); isLiteral {
		e.node = n.Value
	}
	var v any
	if err := unmarshal(&v); err != nil {
		return err
	}
	switch decoded := v.(type) {
	case string:
		e.original = &e.node.GetToken().Origin
		e.decoded = decoded
	}
	e.decoded = v
	return nil
}

func validateExpressionValue[T any](v any, node ast.Node) bool {
	schema := rayo.SchemaOfType[T](rayo.NewSchemaState())
	validator := rayo.NewValidator(rayo.SpecifyFromSchema(schema), func(err rayo.Error) {
		fmt.Fprintln(os.Stderr, err.GetRange().Start, err)
	})
	return rayomicro.Validate(validator, node, v)
}

func testHandleError(err rayo.Error) {
	fmt.Fprintln(os.Stderr, err.GetRange().Start, err)
}

func Eval[E EvaluableGeneric[T], T any](e E, state *State) (T, error) {
	v, err := EvalInterface(e, state)
	if err != nil || v == nil {
		return e.getZeroValue(), err
	}
	if _, isInt := any(e.getZeroValue()).(int); isInt {
		if uint64Value, isUint64 := v.(uint64); isUint64 {
			v = int(uint64Value)
		}
	}
	if v, ok := v.(T); ok {
		return v, nil
	}
	zero := e.getZeroValue()
	if reflect.TypeOf(v).ConvertibleTo(reflect.TypeFor[T]()) {
		return reflect.ValueOf(v).Convert(reflect.TypeFor[T]()).Interface().(T), nil
	}
	fmt.Fprintf(os.Stderr, "%v type is %T, not %T\n", tokens.RangeForNode(e.getNode()).Start, v, zero)
	return zero, errors.New("invalid expression result")
}

func (e *Expression[T]) eval(state *State) (any, error) {
	var v any
	var err error
	if e.original != nil {
		v, err = processTemplate(state, *e.original, e.decoded.(string))
	} else {
		v, err = evalExpression(fmt.Sprint(e.decoded), state)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", tokens.RangeForNode(e.node), err)
	}
	if !validateExpressionValue[T](v, e.node) {
		return nil, errors.New("invalid expression result")
	}
	return v, nil
}

func (*Expression[T]) getZeroValue() T {
	var zero T
	return zero
}

func (e *Expression[_]) getNode() ast.Node {
	return e.node
}

func EvalInterface(e Evaluable, state *State) (any, error) {
	return e.eval(state)
}

func EvalOrStatic[E EvaluableGeneric[T], T any](e E, fallback T, state *State) (T, error) {
	return EvalOrFunc(e, func() T { return fallback }, state)
}

func EvalOrFunc[E EvaluableGeneric[T], T any](e E, fallback func() T, state *State) (T, error) {
	var zero E
	if e != zero {
		return Eval(e, state)
	}
	return fallback(), nil
}

func EvalOrZero[E EvaluableGeneric[T], T any](e E, state *State) (T, error) {
	var zero E
	if e == zero {
		var valueZero T
		return valueZero, nil
	}
	return Eval(e, state)
}

type DirectExpression[T any] struct {
	node ast.Node
	code string
}

func (e DirectExpression[T]) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.Which(
		rayo.HasName("DirectExpression"),
		rayo.HasType(rayo.StringType),
		rayo.HasScalarMatchers(&ExpressionMatcher{
			SchemaType: rayo.SpecifyFromType[T]().GetType(),
			Direct:     true,
		}),
	)
}

func (e *DirectExpression[_]) UnmarshalYAML(unmarshal func(any) error) error {
	if err := unmarshal(&e.node); err != nil {
		return err
	}
	if n, isLiteral := e.node.(*ast.LiteralNode); isLiteral {
		e.node = n.Value
	}
	return unmarshal(&e.code)
}

func (e *DirectExpression[T]) eval(state *State) (any, error) {
	v, err := evalExpression(e.code, state)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", tokens.RangeForNode(e.node), err)
	}
	if !validateExpressionValue[T](v, e.node) {
		return nil, errors.New("invalid expression result")
	}
	return v, nil
}

func (e *DirectExpression[T]) getZeroValue() T {
	var zero T
	return zero
}

func (e *DirectExpression[_]) getNode() ast.Node {
	return e.node
}

type Condition struct {
	DirectExpression[bool]
}

func (c Condition) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.Which(
		rayo.HasName("Condition"),
		rayo.HasType(rayo.BooleanType|rayo.StringType),
		rayo.HasScalarMatchers(&ExpressionMatcher{
			SchemaType: rayo.BooleanType,
			Direct:     true,
		}),
	)
}

func NewDirectExpression[T any](n ast.Node, code string) *DirectExpression[T] {
	return &DirectExpression[T]{
		node: n,
		code: code,
	}
}
