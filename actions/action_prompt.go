// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package actions

import (
	"context"

	"github.com/goccy/go-yaml"
	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
	. "github.com/gorutina/rutina/values"
	. "github.com/gorutina/rutina/yamldata"
	"github.com/pterm/pterm"
)

func promptInterruptFunc(state *State) context.CancelFunc {
	return state.CancelFunc("interrupt signal received")
}

var promptActions = []*Choice[Action]{
	{ID: "confirm", Factory: func() Action {
		return &promptConfirm{}
	}},

	{ID: "input", Factory: func() Action {
		return &promptInput{}
	}},

	{ID: "multi_select", Factory: func() Action {
		return &promptMultiSelect{}
	}},

	{ID: "select", Factory: func() Action {
		return &promptSelect{}
	}},
}

type promptConfirm struct {
	Message     *StringExpression `yaml:"message"`
	Default     *Condition        `yaml:"default,optional"`
	ConfirmText *StringExpression `yaml:"confirm_text,optional"`
	RejectText  *StringExpression `yaml:"reject_text,optional"`
	Delimiter   *StringExpression `yaml:"delimiter,optional"`
}

func (c promptConfirm) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.ReflectsFieldsOn(&c, state)
}

func (c *promptConfirm) run(state *State) (bool, error) {
	printer := pterm.DefaultInteractiveConfirm
	message, err := Eval(c.Message, state)
	if err != nil {
		return false, err
	}
	defaultValue, err := EvalOrStatic(c.Default, printer.DefaultValue, state)
	if err != nil {
		return false, err
	}
	confirmText, err := EvalOrStatic(c.ConfirmText, printer.ConfirmText, state)
	if err != nil {
		return false, err
	}
	rejectText, err := EvalOrStatic(c.RejectText, printer.RejectText, state)
	if err != nil {
		return false, err
	}
	delimiter, err := EvalOrStatic(c.Delimiter, printer.Delimiter, state)
	if err != nil {
		return false, err
	}
	return (&pterm.InteractiveConfirmPrinter{
		DefaultValue:    defaultValue,
		DefaultText:     message,
		TextStyle:       printer.TextStyle,
		ConfirmText:     confirmText,
		ConfirmStyle:    printer.ConfirmStyle,
		RejectText:      rejectText,
		RejectStyle:     printer.RejectStyle,
		SuffixStyle:     printer.SuffixStyle,
		Delimiter:       delimiter,
		OnInterruptFunc: promptInterruptFunc(state),
	}).Show()
}

func (c *promptConfirm) Run(state *State) (any, error) {
	return c.run(state)
}

type promptInput struct {
	Message   *StringExpression `yaml:"message"`
	Default   *StringExpression `yaml:"default,optional"`
	Delimiter *StringExpression `yaml:"delimiter,optional"`
	Mask      *StringExpression `yaml:"mask,optional"`
	MultiLine *Condition        `yaml:"multi_line,optional"`
}

func (i promptInput) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.ReflectsFieldsOn(&i, state)
}

func (i *promptInput) run(state *State) (string, error) {
	printer := pterm.DefaultInteractiveTextInput
	message, err := Eval(i.Message, state)
	if err != nil {
		return "", err
	}
	defaultValue, err := EvalOrStatic(i.Default, printer.DefaultValue, state)
	if err != nil {
		return "", err
	}
	delimiter, err := EvalOrStatic(i.Delimiter, printer.Delimiter, state)
	if err != nil {
		return "", err
	}
	mask, err := EvalOrStatic(i.Mask, printer.Mask, state)
	if err != nil {
		return "", err
	}
	multiLine, err := EvalOrStatic(i.MultiLine, printer.MultiLine, state)
	if err != nil {
		return "", err
	}
	return (&pterm.InteractiveTextInputPrinter{
		TextStyle:       printer.TextStyle,
		DefaultText:     message,
		DefaultValue:    defaultValue,
		Delimiter:       delimiter,
		MultiLine:       multiLine,
		Mask:            mask,
		OnInterruptFunc: promptInterruptFunc(state),
	}).Show()
}

func (i *promptInput) Run(state *State) (any, error) {
	return i.run(state)
}

type promptMultiSelect struct {
	Message                *StringExpression     `yaml:"message"`
	Default                *SliceDynamic[string] `yaml:"default,optional"`
	Options                *SliceDynamic[string] `yaml:"options"`
	CheckmarkChecked       *StringExpression     `yaml:"checkmark_checked,optional"`
	CheckmarkUnchecked     *StringExpression     `yaml:"checkmark_unchecked,optional"`
	Selector               *StringExpression     `yaml:"selector,optional"`
	Filter                 *Condition            `yaml:"filter,optional"`
	FilterInputPlaceholder *StringExpression     `yaml:"filter_input_placeholder,optional"`
	MaxHeight              *IntExpression        `yaml:"max_height,optional"`
	ShowSelectedOptions    *Condition            `yaml:"show_selected_options,optional"`
}

func (m promptMultiSelect) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.ReflectsFieldsOn(&m, state)
}

func (m *promptMultiSelect) run(state *State) ([]string, error) {
	printer := pterm.DefaultInteractiveMultiselect
	message, err := Eval(m.Message, state)
	if err != nil {
		return nil, err
	}
	defaultOptions, err := EvalOrStatic(m.Default, printer.DefaultOptions, state)
	if err != nil {
		return nil, err
	}
	options, err := Eval(m.Options, state)
	if err != nil {
		return nil, err
	}
	checkmarkChecked, err := EvalOrStatic(m.CheckmarkChecked, printer.Checkmark.Checked, state)
	if err != nil {
		return nil, err
	}
	checkmarkUnchecked, err := EvalOrStatic(m.CheckmarkUnchecked, printer.Checkmark.Unchecked, state)
	if err != nil {
		return nil, err
	}
	selector, err := EvalOrStatic(m.Selector, printer.Selector, state)
	if err != nil {
		return nil, err
	}
	filter, err := EvalOrStatic(m.Filter, printer.Filter, state)
	if err != nil {
		return nil, err
	}
	filterInputPlaceholder, err := EvalOrStatic(m.FilterInputPlaceholder, printer.FilterInputPlaceholder, state)
	if err != nil {
		return nil, err
	}
	maxHeight, err := EvalOrStatic(m.MaxHeight, printer.MaxHeight, state)
	if err != nil {
		return nil, err
	}
	showSelectedOptions, err := EvalOrStatic(m.ShowSelectedOptions, printer.ShowSelectedOptions, state)
	if err != nil {
		return nil, err
	}
	return (&pterm.InteractiveMultiselectPrinter{
		DefaultText:    message,
		TextStyle:      printer.TextStyle,
		Options:        options,
		OptionStyle:    printer.OptionStyle,
		DefaultOptions: defaultOptions,
		MaxHeight:      maxHeight,
		Selector:       selector,
		SelectorStyle:  printer.SelectorStyle,
		Filter:         filter,
		Checkmark: &pterm.Checkmark{
			Checked:   checkmarkChecked,
			Unchecked: checkmarkUnchecked,
		},
		OnInterruptFunc:        promptInterruptFunc(state),
		ShowSelectedOptions:    showSelectedOptions,
		FilterInputPlaceholder: filterInputPlaceholder,
		KeySelect:              printer.KeySelect,
		KeyConfirm:             printer.KeyConfirm,
	}).Show()
}

func (m *promptMultiSelect) Run(state *State) (any, error) {
	return m.run(state)
}

type promptSelect struct {
	Message                *StringExpression     `yaml:"message"`
	Default                *StringExpression     `yaml:"default,optional"`
	Options                *SliceDynamic[string] `yaml:"options"`
	Selector               *StringExpression     `yaml:"selector,optional"`
	Filter                 *Condition            `yaml:"filter,optional"`
	FilterInputPlaceholder *StringExpression     `yaml:"filter_input_placeholder,optional"`
	MaxHeight              *IntExpression        `yaml:"max_height,optional"`
}

func (s promptSelect) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.ReflectsFieldsOn(&s, state)
}

func (s *promptSelect) run(state *State) (string, error) {
	printer := pterm.DefaultInteractiveSelect
	message, err := Eval(s.Message, state)
	if err != nil {
		return "", err
	}
	defaultOption, err := EvalOrStatic(s.Default, printer.DefaultOption, state)
	if err != nil {
		return "", err
	}
	options, err := Eval(s.Options, state)
	if err != nil {
		return "", err
	}
	selector, err := EvalOrStatic(s.Selector, printer.Selector, state)
	if err != nil {
		return "", err
	}
	filter, err := EvalOrStatic(s.Filter, printer.Filter, state)
	if err != nil {
		return "", err
	}
	filterInputPlaceholder, err := EvalOrStatic(s.FilterInputPlaceholder, printer.FilterInputPlaceholder, state)
	if err != nil {
		return "", err
	}
	maxHeight, err := EvalOrStatic(s.MaxHeight, printer.MaxHeight, state)
	if err != nil {
		return "", err
	}
	return (&pterm.InteractiveSelectPrinter{
		TextStyle:              printer.TextStyle,
		DefaultText:            message,
		Options:                options,
		OptionStyle:            printer.OptionStyle,
		DefaultOption:          defaultOption,
		MaxHeight:              maxHeight,
		Selector:               selector,
		SelectorStyle:          printer.SelectorStyle,
		OnInterruptFunc:        promptInterruptFunc(state),
		Filter:                 filter,
		FilterInputPlaceholder: filterInputPlaceholder,
	}).Show()
}

func (s *promptSelect) Run(state *State) (any, error) {
	return s.run(state)
}

// Atom prompt shows an interactive prompt to the user.
type actionPrompt struct {
	Prompt Action
}

func (actionPrompt) MetaExamples() []string {
	return []string{`
- var: MayContinue
  prompt:
    type: confirm
    message: "Do you want to continue?"
`, `
- var: Name
  prompt:
    type: input
    message: "What is your name?"
    placeholder: "John Doe"
`, `
- var: Food
  prompt:
    type: multi_select
    message: "Which of these foods do you like?"
    options:
      - "Pizza"
      - "Fries"
      - "Falafel"
      - "Sushi"
`, `
- var: Season
  prompt:
    type: select
    message: "What is your favorite season?"
    options:
      - "Spring"
      - "Summer"
      - "Fall"
      - "Winter"
`, `
- var: EditedText
  prompt:
    type: text
    message: "You may edit this text to your liking."
    default: |-
      This is a
      multi-line example
      that can be edited.
`}
}

func (p actionPrompt) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.Mapping(p.MappingOption(state))
}

func (actionPrompt) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	opts := make([]rayo.ChoicesOption, 0, len(promptActions))
	for _, c := range promptActions {
		opts = append(opts, rayo.HasChoice(c.ID, c.Factory().MappingOption(state)))
	}
	return rayo.HasProp("prompt", rayo.Mapping(
		rayo.HasDisjunctUnion("type", opts...),
	))
}

func (p *actionPrompt) UnmarshalYAML(ctx context.Context, unmarshal func(any) error) error {
	var decoded map[string]yaml.RawMessage
	if err := unmarshal(&decoded); err != nil {
		return err
	}
	unmarshal = func(a any) error {
		return yaml.UnmarshalContext(ctx, decoded["prompt"], a)
	}
	var v struct {
		Type string `yaml:"type"`
	}
	if err := unmarshal(&v); err != nil {
		return err
	}

	var prompt Action
	for _, c := range promptActions {
		if c.ID == v.Type {
			action := c.Factory()
			if err := unmarshal(action); err != nil {
				return err
			}
			prompt = action
			break
		}
	}
	if prompt == nil {
		return nil
	}
	p.Prompt = prompt
	return nil
}

func (p *actionPrompt) Run(state *State) (any, error) {
	return p.Prompt.Run(state)
}

func init() {
	registerAtom("prompt", func() Action {
		return &actionPrompt{}
	})
}
