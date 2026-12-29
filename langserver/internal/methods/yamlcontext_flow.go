// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package methods

import (
	"unicode"

	"go.lsp.dev/protocol"
)

type flowFrame struct {
	seq        bool
	keys       []string
	values     map[string]string
	items      int
	pending    string
	afterColon bool
	pathLen    int
}

func resolveFlowYAMLContext(src []byte, pos protocol.Position) (yamlContext, bool) {
	s := string(src)
	end := offsetOf(s, pos)
	if end > len(s) {
		end = len(s)
	}

	stack := make([]frame, 0, 8)
	seqCounts := map[int]int{}
	push := blockPush(&stack)

	flow := make([]flowFrame, 0, 4)
	var path []pathSeg

	quote := byte(0)
	escape := false
	comment := false
	lineStart := 0
	i := 0

	flushBlockLine := func(line string) {
		pl := parseYAMLLine(line)
		if pl.empty {
			return
		}
		for k := range seqCounts {
			if k > pl.indent {
				delete(seqCounts, k)
			}
		}
		if pl.isSeq {
			idx := seqCounts[pl.indent]
			seqCounts[pl.indent] = idx + 1
			ii := idx
			keys, vals := sequenceItemKeys(splitLines(line), 0)
			push(pl.indent, pathSeg{Index: &ii, Keys: keys, Values: vals})
			if pl.key != "" && !pl.hasValue {
				push(seqBareKeyIndent(pl), pathSeg{Key: pl.key})
			}
			return
		}
		if pl.key != "" {
			push(pl.indent, pathSeg{Key: pl.key})
		}
	}

	syncPathFromBlock := func() {
		path = path[:0]
		for _, f := range stack {
			path = append(path, f.seg)
		}
	}

	for i < end {
		c := s[i]

		if quote != 0 {
			if escape {
				escape = false
			} else if quote == '"' && c == '\\' {
				escape = true
			} else if c == quote {
				quote = 0
			}
			i++
			continue
		}
		if comment {
			if c == '\n' {
				comment = false
				if len(flow) == 0 {
					flushBlockLine(s[lineStart:i])
					syncPathFromBlock()
					lineStart = i + 1
				}
			}
			i++
			continue
		}
		if c == '#' && (i == 0 || unicode.IsSpace(rune(s[i-1]))) {
			comment = true
			i++
			continue
		}
		if c == '\'' || c == '"' {
			quote = c
			i++
			continue
		}

		if len(flow) == 0 {
			if c == '\n' {
				flushBlockLine(s[lineStart:i])
				syncPathFromBlock()
				lineStart = i + 1
				i++
				continue
			}
			if (c == '{' || c == '[') && !isTemplateBrace(s, i) {
				flushBlockLine(s[lineStart:i])
				syncPathFromBlock()
				ff := flowFrame{seq: c == '[', pathLen: len(path)}
				if c == '[' {
					ff.items = 1
					path = append(path, pathSeg{Index: idxPtr(0)})
				}
				flow = append(flow, ff)
				i++
				continue
			}
			i++
			continue
		}

		// inside flow
		if c == '\n' {
			i++
			continue
		}
		if unicode.IsSpace(rune(c)) {
			i++
			continue
		}

		top := &flow[len(flow)-1]
		if (c == '{' || c == '[') && isTemplateBrace(s, i) {
			i++
			continue
		}
		switch c {
		case '{', '[':
			child := flowFrame{seq: c == '[', pathLen: len(path)}
			if c == '[' {
				child.items = 1
				path = append(path, pathSeg{Index: idxPtr(0)})
			}
			flow = append(flow, child)
			i++
		case '}', ']':
			path = path[:top.pathLen]
			flow = flow[:len(flow)-1]
			if len(flow) > 0 {
				ft := &flow[len(flow)-1]
				ft.afterColon = false
				ft.pending = ""
			}
			i++
		case ',':
			path = path[:top.pathLen]
			top.afterColon = false
			top.pending = ""
			if top.seq {
				idx := top.items
				top.items++
				path = append(path, pathSeg{Index: idxPtr(idx)})
			}
			i++
		case ':':
			if !top.seq {
				top.afterColon = true
				if top.pending != "" {
					path = append(path, pathSeg{Key: top.pending})
					top.keys = append(top.keys, top.pending)
				}
			}
			i++
		default:
			tok, next := readFlowToken(s, i, end)
			if !top.seq && !top.afterColon {
				top.pending = tok
			} else if !top.seq && top.afterColon && top.pending != "" {
				if top.values == nil {
					top.values = map[string]string{}
				}
				val := unquotePlainScalar(tok)
				top.values[top.pending] = val
				stampIndexValue(path, top.pending, val)
			}
			i = next
		}
	}

	if len(flow) == 0 {
		return yamlContext{}, false
	}

	top := flow[len(flow)-1]
	kind := contextKey
	sibs := top.keys
	if top.seq {
		kind = contextSeqItem
		sibs = nil
	} else if top.afterColon {
		kind = contextValue
	}

	return yamlContext{
		Path:          append([]pathSeg(nil), path...),
		Kind:          kind,
		Indent:        int(pos.Character),
		SiblingKeys:   sibs,
		SiblingValues: top.values,
		HasDashOnLine: true,
		Flow:          true,
	}, true
}

func readFlowToken(s string, i, end int) (string, int) {
	start := i
	for i < end {
		c := s[i]
		if c == ',' || c == ':' || c == '{' || c == '}' || c == '[' || c == ']' || c == '#' || c == '\n' {
			break
		}
		if unicode.IsSpace(rune(c)) {
			break
		}
		i++
	}
	return s[start:i], i
}

func isTemplateBrace(s string, i int) bool {
	if i >= len(s) || s[i] != '{' {
		return false
	}
	if i > 0 && (s[i-1] == '$' || s[i-1] == '{') {
		return true
	}
	return false
}

func idxPtr(i int) *int {
	n := i
	return &n
}

func stampIndexValue(path []pathSeg, key, val string) {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i].Index != nil {
			if path[i].Values == nil {
				path[i].Values = map[string]string{}
			}
			path[i].Values[key] = val
			return
		}
	}
}

func offsetOf(s string, pos protocol.Position) int {
	line := 0
	i := 0
	for i < len(s) && line < int(pos.Line) {
		if s[i] == '\n' {
			line++
		}
		i++
	}
	col := 0
	for i < len(s) && s[i] != '\n' && col < int(pos.Character) {
		i++
		col++
	}
	return i
}

func blockPush(stack *[]frame) func(int, pathSeg) {
	return func(ind int, seg pathSeg) {
		st := *stack
		for len(st) > 0 {
			top := st[len(st)-1]
			if top.indent > ind {
				st = st[:len(st)-1]
				continue
			}
			if top.indent == ind && (seg.Index != nil || top.seg.Index != nil) {
				if top.seg.Index != nil {
					st = st[:len(st)-1]
					continue
				}
				if seg.Index != nil {
					break
				}
			}
			if top.indent >= ind {
				st = st[:len(st)-1]
				continue
			}
			break
		}
		st = append(st, frame{indent: ind, seg: seg})
		*stack = st
	}
}
