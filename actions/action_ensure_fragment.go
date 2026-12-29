// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package actions

import (
	"bytes"
	"context"
	"regexp"

	"github.com/google/renameio/v2"
	"github.com/gorutina/rutina/actions/filesys"
	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
	. "github.com/gorutina/rutina/values"
	. "github.com/gorutina/rutina/yamldata"
)

type manipulationPick string

const (
	manipulationPickFirst manipulationPick = "first"
	manipulationPickLast  manipulationPick = "last"
	manipulationPickAll   manipulationPick = "all"
)

func (manipulationPick) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.Enum(
		string(manipulationPickFirst),
		string(manipulationPickLast),
		string(manipulationPickAll),
	)
}

type manipulationFallbackPosition string

const (
	manipulationFallbackPositionBOF                   manipulationFallbackPosition = "bof"
	manipulationFallbackPositionEOF                   manipulationFallbackPosition = "eof"
	manipulationFallbackPositionBeforeFallbackPattern manipulationFallbackPosition = "before_fallback_pattern"
	manipulationFallbackPositionAfterFallbackPattern  manipulationFallbackPosition = "after_fallback_pattern"
)

const eol = '\n'

type regexpEditor struct {
	text   []byte
	inline bool
}

func (e *regexpEditor) lineBounds(loc []int) (int, int) {
	start := bytes.LastIndexByte(e.text[:loc[0]], eol) + 1
	end := loc[1]
	if end == loc[0] || e.text[end-1] != eol {
		if idx := bytes.IndexByte(e.text[end:], eol); idx != -1 {
			end += idx + 1
		} else {
			end = len(e.text)
		}
	}
	return start, end
}

func (e *regexpEditor) capturingGroups(loc []int) []string {
	groups := make([]string, len(loc)/2)
	for idx := range len(groups) {
		if loc[idx*2] == -1 {
			groups[idx] = ""
		} else {
			groups[idx] = string(e.text[loc[idx*2]:loc[idx*2+1]])
		}
	}
	return groups
}

func (e *regexpEditor) editSingle(loc []int, mode editMode, fn func([]string) (string, error)) ([]byte, error) {
	groups := e.capturingGroups(loc)
	insertStr, err := fn(groups)
	if err != nil {
		return e.text, err
	}

	start, end := loc[0], loc[1]
	if !e.inline {
		start, end = e.lineBounds(loc)
	}

	buf := &bytes.Buffer{}
	buf.Write(e.text[:start])

	switch mode {
	case modeReplace:
		buf.WriteString(insertStr)
	case modeInsertBefore:
		buf.WriteString(insertStr)
		buf.Write(e.text[start:end])
	case modeInsertAfter:
		buf.Write(e.text[start:end])
		if !e.inline && end > 0 && e.text[end-1] != eol {
			buf.WriteByte(eol)
		}
		buf.WriteString(insertStr)
	}

	buf.Write(e.text[end:])
	return buf.Bytes(), nil
}

func (e *regexpEditor) editAll(re *regexp.Regexp, mode editMode, fn func([]string) (string, error)) ([]byte, error, bool) {
	locs := re.FindAllSubmatchIndex(e.text, -1)
	if len(locs) == 0 {
		return e.text, nil, false
	}

	strs := make([]string, 0, len(locs))
	for _, loc := range locs {
		val, err := fn(e.capturingGroups(loc))
		if err != nil {
			return nil, err, false
		}
		strs = append(strs, val)
	}

	buf := &bytes.Buffer{}
	var lastPos int
	for idx, loc := range locs {
		start, end := loc[0], loc[1]
		if !e.inline {
			start, end = e.lineBounds(loc)
			if start < lastPos {
				start = lastPos
			}
		}

		buf.Write(e.text[lastPos:start])

		switch mode {
		case modeReplace:
			buf.WriteString(strs[idx])
		case modeInsertBefore:
			buf.WriteString(strs[idx])
			buf.Write(e.text[start:end])
		case modeInsertAfter:
			buf.Write(e.text[start:end])
			if !e.inline && end > 0 && e.text[end-1] != eol {
				buf.WriteByte(eol)
			}
			buf.WriteString(strs[idx])
		}

		lastPos = end
	}
	buf.Write(e.text[lastPos:])
	return buf.Bytes(), nil, true
}

func (e *regexpEditor) editFirst(re *regexp.Regexp, mode editMode, fn func([]string) (string, error)) ([]byte, error, bool) {
	loc := re.FindSubmatchIndex(e.text)
	if loc == nil {
		return e.text, nil, false
	}
	res, err := e.editSingle(loc, mode, fn)
	return res, err, err == nil
}

func (e *regexpEditor) editLast(re *regexp.Regexp, mode editMode, fn func([]string) (string, error)) ([]byte, error, bool) {
	locs := re.FindAllSubmatchIndex(e.text, -1)
	if len(locs) == 0 {
		return e.text, nil, false
	}
	res, err := e.editSingle(locs[len(locs)-1], mode, fn)
	return res, err, err == nil
}

func (e *regexpEditor) edit(pick manipulationPick, re *regexp.Regexp, mode editMode, fn func([]string) (string, error)) ([]byte, error, bool) {
	switch pick {
	default:
		return e.editLast(re, mode, fn)
	case manipulationPickFirst:
		return e.editFirst(re, mode, fn)
	case manipulationPickAll:
		return e.editAll(re, mode, fn)
	}
}

// Atom ensure_fragment replaces text matched by a regular expression.
//
// "pattern" is compiled as a Go regexp. "value" is the replacement; "groups"
// holds the full match and the capturing groups. "pick" selects "first",
// "last", or "all" matches; "last" is the default. Unless "inline" is true, the
// whole line of a match is replaced, and a trailing newline is added to "value"
// when it has none.
//
// If nothing matches, "fallback_position" decides where "value" is inserted:
// "bof", "eof", "before_fallback_pattern", or "after_fallback_pattern". The
// last two use "fallback_pattern" and "fallback_pick". If that pattern is also
// missing, "value" is appended. The file is written only when its content
// changes.
type actionEnsureFragment struct {
	Path             filesys.PathChoice           `yaml:"path"`
	Pattern          *StringExpression            `yaml:"pattern" rayo:"-"`
	Value            *StringExpression            `yaml:"value"`
	Pick             manipulationPick             `yaml:"pick,optional"`
	FallbackPosition manipulationFallbackPosition `yaml:"fallback_position" rayo:"-"`
	FallbackPattern  *StringExpression            `yaml:"fallback_pattern" rayo:"-"`
	FallbackPick     manipulationPick             `yaml:"fallback_pick" rayo:"-"`
	Inline           *Condition                   `yaml:"inline,optional"`
}

func (actionEnsureFragment) MetaExamples() []string {
	return []string{`
- ensure_fragment:
    path: "entry::config.txt"
    pattern: "^version:.*"
    value: "version: 2"
    pick: first
    fallback_position: eof
`}
}

func (e *actionEnsureFragment) UnmarshalYAML(ctx context.Context, unmarshal func(any) error) error {
	type A actionEnsureFragment
	return UnmarshalFlat[any](ctx, unmarshal, "ensure_fragment", "", (*A)(e))
}

func (e actionEnsureFragment) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	withFallbackProps := rayo.Group(
		rayo.HasProp("fallback_pattern", rayo.Which(rayo.HasName("RegExp"), rayo.HasType(rayo.StringType))),
		rayo.HasProp("fallback_pick", rayo.SchemaOf(&e.FallbackPick, state), rayo.Optional),
	)
	return rayo.HasProp("ensure_fragment", rayo.Mapping(
		rayo.ReflectsFieldsOn(&e, state),
		rayo.HasProp("pattern", rayo.Which(rayo.HasName("RegExp"), rayo.HasType(rayo.StringType))),
		rayo.HasDisjunctUnion("fallback_position",
			rayo.HasChoice(string(manipulationFallbackPositionBOF)),
			rayo.HasChoice(string(manipulationFallbackPositionEOF)),
			rayo.HasChoice(string(manipulationFallbackPositionBeforeFallbackPattern),
				withFallbackProps,
			),
			rayo.HasChoice(string(manipulationFallbackPositionAfterFallbackPattern),
				withFallbackProps,
			),
		),
	))
}

type editMode int

const (
	modeReplace editMode = iota
	modeInsertBefore
	modeInsertAfter
)

func (e *actionEnsureFragment) run(state *State) error {
	root, p, err := filesys.OpenRoot(state, &e.Path)
	if err != nil {
		return err
	}
	pattern, err := Eval(e.Pattern, state)
	if err != nil {
		return err
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return err
	}

	editor := &regexpEditor{}
	editor.text, err = root.ReadFile(p)
	if err != nil {
		return err
	}
	editor.inline, err = EvalOrZero(e.Inline, state)
	if err != nil {
		return err
	}

	matchFn := func(groups []string) (string, error) {
		value, err := Eval(e.Value, state.With("groups", groups))
		if !editor.inline && err == nil && (len(value) == 0 || value[len(value)-1] != eol) {
			value += string(eol)
		}
		return value, err
	}

	newContent, err, found := editor.edit(e.Pick, re, modeReplace, matchFn)
	if err != nil {
		return err
	}
	if found {
		if bytes.EqualFold(editor.text, newContent) {
			return nil
		}
		return renameio.WriteFile(p, newContent, 0o666, renameio.WithRoot(root))
	}

	switch e.FallbackPosition {
	case manipulationFallbackPositionBOF, manipulationFallbackPositionEOF:
		mode := modeInsertBefore
		if e.FallbackPosition == manipulationFallbackPositionEOF {
			mode = modeInsertAfter
		}

		newContent, err = editor.editSingle([]int{0, len(editor.text)}, mode, matchFn)
		if err != nil {
			return err
		}

	case manipulationFallbackPositionBeforeFallbackPattern, manipulationFallbackPositionAfterFallbackPattern:
		mode := modeInsertBefore
		if e.FallbackPosition == manipulationFallbackPositionAfterFallbackPattern {
			mode = modeInsertAfter
		}
		fallbackPattern, err := Eval(e.FallbackPattern, state)
		if err != nil {
			return err
		}
		fallbackRe, err := regexp.Compile(fallbackPattern)
		if err != nil {
			return err
		}
		newContent, err, found = editor.edit(e.FallbackPick, fallbackRe, mode, matchFn)
		if err != nil {
			return err
		}
		if !found {
			newContent, err = editor.editSingle([]int{0, len(editor.text)}, modeInsertAfter, matchFn)
			if err != nil {
				return err
			}
		}

	default:
		panic("impossible")
	}

	if bytes.EqualFold(editor.text, newContent) {
		return nil
	}
	return renameio.WriteFile(p, newContent, 0o666, renameio.WithRoot(root))
}

func (e *actionEnsureFragment) Run(state *State) (any, error) {
	return nil, e.run(state)
}

func init() {
	registerAtom("ensure_fragment", func() Action {
		return &actionEnsureFragment{}
	})
}
