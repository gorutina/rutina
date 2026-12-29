// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package actions

import (
	"context"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"

	"github.com/goccy/go-yaml/ast"
	"github.com/gookit/color"
	"github.com/gorutina/rutina/actions/colorconv"
	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
	. "github.com/gorutina/rutina/values"
	. "github.com/gorutina/rutina/yamldata"
	"github.com/pterm/pterm"
)

type printMapping struct {
	Ref     *string
	Content any
	PrintContentOptions
}

type printReference struct {
	typ reflect.Type
	ptr uintptr
}

func formatPrintValue(value any) string {
	return formatPrintReflectValue(reflect.ValueOf(value), map[printReference]bool{})
}

func formatPrintReflectValue(value reflect.Value, active map[printReference]bool) string {
	if !value.IsValid() {
		return fmt.Sprint(nil)
	}

	for value.Kind() == reflect.Interface {
		if value.IsNil() {
			return fmt.Sprint(nil)
		}
		value = value.Elem()
	}

	switch value.Kind() {
	case reflect.Map:
		if value.IsNil() {
			return "map[]"
		}
		ref := printReference{value.Type(), value.Pointer()}
		if active[ref] {
			return "<cycle>"
		}
		active[ref] = true
		defer delete(active, ref)

		type entry struct{ key, value string }
		entries := make([]entry, 0, value.Len())
		iter := value.MapRange()
		for iter.Next() {
			entries = append(entries, entry{
				key:   formatPrintReflectValue(iter.Key(), active),
				value: formatPrintReflectValue(iter.Value(), active),
			})
		}
		sort.Slice(entries, func(i, j int) bool { return entries[i].key < entries[j].key })
		var text strings.Builder
		text.WriteString("map[")
		for i, entry := range entries {
			if i > 0 {
				text.WriteByte(' ')
			}
			text.WriteString(entry.key)
			text.WriteByte(':')
			text.WriteString(entry.value)
		}
		text.WriteByte(']')
		return text.String()
	case reflect.Slice, reflect.Array:
		if value.Kind() == reflect.Slice && value.IsNil() {
			return "[]"
		}
		var ref printReference
		if value.Kind() == reflect.Slice && value.Len() > 0 {
			ref = printReference{value.Type(), value.Pointer()}
			if active[ref] {
				return "<cycle>"
			}
			active[ref] = true
			defer delete(active, ref)
		}
		var text strings.Builder
		text.WriteByte('[')
		for i := range value.Len() {
			if i > 0 {
				text.WriteByte(' ')
			}
			text.WriteString(formatPrintReflectValue(value.Index(i), active))
		}
		text.WriteByte(']')
		return text.String()
	case reflect.Pointer:
		if value.IsNil() {
			return "<nil>"
		}
		ref := printReference{value.Type(), value.Pointer()}
		if active[ref] {
			return "<cycle>"
		}
		active[ref] = true
		defer delete(active, ref)
		return "&" + formatPrintReflectValue(value.Elem(), active)
	case reflect.Struct:
		var text strings.Builder
		text.WriteByte('{')
		for i := range value.NumField() {
			if i > 0 {
				text.WriteByte(' ')
			}
			text.WriteString(formatPrintReflectValue(value.Field(i), active))
		}
		text.WriteByte('}')
		return text.String()
	default:
		if !value.CanInterface() {
			return fmt.Sprint(value)
		}
		return fmt.Sprint(value.Interface())
	}
}

type PrintContentOptions struct {
	Style *Stylesheet `yaml:"style,optional"`
}

type printable struct {
	Decoded any
}

func (p printable) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.Circular(func(self *rayo.Schema) *rayo.Schema {
		return rayo.Which(
			rayo.HasName("Printer"),
			rayo.HasItems(self),
			rayo.HasScalarMatchers(&ExpressionMatcher{SchemaType: rayo.AnyType}),
			rayo.HasMappingOptions(
				rayo.HasProp("content", self, rayo.WithDependent(
					rayo.ReflectsFieldsOnType[PrintContentOptions](state),
				)),
				rayo.HasProp("ref", rayo.String(), rayo.Optional),
			),
		)
	})
}

func (p *printable) UnmarshalYAML(unmarshal func(any) error) error {
	var node ast.Node
	if err := unmarshal(&node); err != nil {
		return err
	}
	switch node.Type() {
	case ast.MappingType:
		var data struct {
			Content             *printable `yaml:"content"`
			Ref                 *string    `yaml:"ref"`
			PrintContentOptions `yaml:",inline"`
		}
		if err := unmarshal(&data); err != nil {
			return err
		}
		var content any
		if data.Content != nil {
			content = data.Content.Decoded
		}
		p.Decoded = &printMapping{
			Content:             content,
			PrintContentOptions: data.PrintContentOptions,
			Ref:                 data.Ref,
		}
		return nil
	case ast.SequenceType:
		var data []*printable
		if err := unmarshal(&data); err != nil {
			return err
		}
		v := make([]any, 0, len(data))
		for _, item := range data {
			var content any
			if item != nil {
				content = item.Decoded
			}
			v = append(v, content)
		}
		p.Decoded = v
		return nil
	default:
		var v Expression[any]
		if err := unmarshal(&v); err != nil {
			return err
		}
		p.Decoded = &v
		return nil
	}
}

func doPrint(state *State, value any) (string, error) {
	switch value := value.(type) {
	case *printMapping:
		renderFunc := func(str string) string { return str }
		if value.Style != nil {
			style, err := renderStyle(value.Style, state)
			if err != nil {
				return "", err
			}
			renderFunc = func(str string) string {
				return style(str)
			}
		}
		v, err := doPrint(state, value.Content)
		if err != nil {
			return "", err
		}
		return renderFunc(v), nil
	case []any:
		var text strings.Builder
		for _, content := range value {
			child, err := doPrint(state, content)
			if err != nil {
				return "", err
			}
			text.WriteString(child)
		}
		return text.String(), nil
	case *Expression[any]:
		v, err := Eval(value, state)
		if err != nil {
			return "", err
		}
		return formatPrintValue(v), nil
	default:
		return "", nil
	}
}

type Stylesheet struct {
	Foreground    *StringExpression `yaml:"foreground,optional"`
	Background    *StringExpression `yaml:"background,optional"`
	Blink         *Condition        `yaml:"blink,optional"`
	Bold          *Condition        `yaml:"bold,optional"`
	Concealed     *Condition        `yaml:"concealed,optional"`
	Faint         *Condition        `yaml:"faint,optional"`
	Italic        *Condition        `yaml:"italic,optional"`
	Reverse       *Condition        `yaml:"reverse,optional"`
	Strikethrough *Condition        `yaml:"strikethrough,optional"`
	Underscore    *Condition        `yaml:"underscore,optional"`
}

func renderStyle(s *Stylesheet, state *State) (func(...any) string, error) {
	style := pterm.Style{}
	var rgbStyle *pterm.RGBStyle
	var fgBasic *color.Color

	if s.Foreground != nil {
		foreground, err := Eval(s.Foreground, state)
		if err != nil {
			return nil, err
		}
		switch fg := colorconv.FromString(foreground, true, false).(type) {
		case color.Color:
			fgBasic = &fg
			style = append(style, pterm.Color(fg))
		case color.RGBColor:
			st := pterm.NewRGBStyle(pterm.NewRGB(fg[0], fg[1], fg[2]))
			rgbStyle = &st
		}
	}

	if s.Background != nil {
		background, err := Eval(s.Background, state)
		if err != nil {
			return nil, err
		}
		switch bg := colorconv.FromString(background, true, true).(type) {
		case color.Color:
			if rgbStyle == nil {
				style = append(style, pterm.Color(bg.ToBg()))
				break
			}
			rgb := bg.ToBg().RGB()
			st := pterm.NewRGBStyle(rgbStyle.Foreground, pterm.NewRGB(rgb[0], rgb[1], rgb[2]))
			rgbStyle = &st
		case color.RGBColor:
			bgRGB := pterm.NewRGB(bg[0], bg[1], bg[2])
			fgRGB := pterm.NewRGB(255, 255, 255)
			switch {
			case rgbStyle != nil:
				fgRGB = rgbStyle.Foreground
			case fgBasic != nil:
				c := fgBasic.RGB()
				fgRGB = pterm.NewRGB(c[0], c[1], c[2])
			}
			st := pterm.NewRGBStyle(fgRGB, bgRGB)
			rgbStyle = &st
		}
	}

	for _, a := range [...]struct {
		expr  *Condition
		color pterm.Color
	}{
		{s.Blink, pterm.Blink},
		{s.Bold, pterm.Bold},
		{s.Concealed, pterm.Concealed},
		{s.Faint, pterm.Fuzzy},
		{s.Italic, pterm.Italic},
		{s.Reverse, pterm.Reverse},
		{s.Strikethrough, pterm.Strikethrough},
		{s.Underscore, pterm.Underscore},
	} {
		if a.expr == nil {
			continue
		}
		cond, err := Eval(a.expr, state)
		if err != nil {
			return nil, err
		}
		if cond {
			style = append(style, a.color)
		} else {
			style = style.RemoveColor(a.color)
		}
	}

	if rgbStyle != nil {
		rgbStyle.Options = style
		return rgbStyle.Sprint, nil
	}
	return style.Sprint, nil
}

// Atom print outputs text to the command line. Supports rendering with
// breakdown into segments and children. At the root level or in conjunction
// with the "content" property, the style that applies to the segment can be
// customized.
type actionPrint struct {
	Printer printable
}

func (actionPrint) MetaExamples() []string {
	return []string{`
- print: "Simple message"

- print:
    content: "Success message"
    style:
      foreground: "green"

- print:
    - content: "Success message\n"
      style:
        foreground: "green"
    - content:
        - "Some text with the word "
        - content: "red"
          style:
            bold: true
            foreground: "red"
        - " in it"
`}
}

func (p actionPrint) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.HasProp("print", rayo.SchemaOfType[printable](state), rayo.WithDependent(
		rayo.ReflectsFieldsOnType[PrintContentOptions](state),
	))
}

func (p *actionPrint) UnmarshalYAML(ctx context.Context, unmarshal func(any) error) error {
	return UnmarshalFlat[any](ctx, unmarshal, "print", "", &p.Printer)
}

func (p *actionPrint) run(state *State) error {
	str, err := doPrint(state, p.Printer.Decoded)
	if err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, str)
	return nil
}

func (p *actionPrint) Run(state *State) (any, error) {
	return nil, p.run(state)
}

func init() {
	registerAtom("print", func() Action {
		return &actionPrint{}
	})
}
