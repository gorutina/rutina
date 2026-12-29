// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package methods

import (
	"strings"
	"unicode"

	"go.lsp.dev/protocol"
)

type contextKind int

const (
	contextKey contextKind = iota
	contextValue
	contextSeqItem
	contextNone
)

type pathSeg struct {
	Key    string
	Index  *int
	Keys   []string
	Values map[string]string
}

type yamlContext struct {
	Path          []pathSeg
	Kind          contextKind
	Indent        int
	SiblingKeys   []string
	SiblingValues map[string]string
	HasDashOnLine bool
	Flow          bool
	ReplaceKey    bool
	KeyCol        int
	ColonCol      int
}

type parsedLine struct {
	indent   int
	empty    bool
	isSeq    bool
	key      string
	value    string
	hasValue bool
	colonCol int
	dashCol  int
	keyCol   int
}

type frame struct {
	indent int
	seg    pathSeg
}

func resolveYAMLContext(src []byte, pos protocol.Position) yamlContext {
	if yc, ok := resolveFlowYAMLContext(src, pos); ok {
		return yc
	}

	lines := splitLines(string(src))
	lineIdx := int(pos.Line)
	if lineIdx < 0 {
		lineIdx = 0
	}
	for len(lines) <= lineIdx {
		lines = append(lines, "")
	}

	curRaw := lines[lineIdx]
	cur := parseYAMLLine(curRaw)
	col := int(pos.Character)
	if col < 0 {
		col = 0
	}

	indent := cur.indent
	if cur.empty {
		if strings.TrimSpace(curRaw) == "" {
			indent = col
		}
	}

	kind := contextKey
	if !cur.empty {
		contentCol := cur.indent
		if cur.isSeq && cur.dashCol >= 0 {
			contentCol = cur.dashCol
		}
		switch {
		case col < contentCol:
			kind = contextNone
		case cur.isSeq && cur.key == "" && col >= cur.dashCol:
			// Bare `-` / `- ` item: the dash is the item, allow completion on it.
			kind = contextSeqItem
		case col <= contentCol:
			kind = contextNone
		case cur.key != "" && cur.colonCol >= 0 && col > cur.colonCol:
			kind = contextValue
		case cur.isSeq && col > cur.dashCol:
			kind = contextSeqItem
		default:
			kind = contextKey
		}
	}

	if kind == contextNone {
		return yamlContext{Kind: contextNone}
	}

	stack, seqCounts := buildStack(lines, lineIdx)

	path := make([]pathSeg, 0, len(stack)+1)
	cut := indent
	if kind == contextValue {
		cut = cur.indent
	}
	// Empty / key-prefix line at the same column as existing `-` items belongs
	// to that sequence (typical `steps:` / `-` sharing indent), not to the
	// parent mapping (which would leak routine-level ActionOptions).
	if kind == contextKey && cur.empty {
		for _, f := range stack {
			if f.indent == cut && f.seg.Index != nil {
				kind = contextSeqItem
				break
			}
		}
	}
	for _, f := range stack {
		keep := f.indent < cut
		// A block sequence may start on the next line at the same indent as its key:
		//   steps:
		//   - print: ...
		if (kind == contextSeqItem || cur.isSeq) && f.indent == cut && f.seg.Key != "" && f.seg.Index == nil {
			keep = true
		}
		if keep {
			path = append(path, f.seg)
		}
	}

	if kind == contextValue && cur.key != "" {
		if cur.isSeq {
			idx := seqCounts[cur.indent]
			ii := idx
			path = append(path, pathSeg{Index: &ii})
		}
		path = append(path, pathSeg{Key: cur.key})
	}

	if kind == contextSeqItem {
		idx := seqCounts[indent]
		if cur.isSeq {
			idx = seqCounts[cur.indent]
		}
		ii := idx
		path = append(path, pathSeg{Index: &ii})
	}

	sibIndent := indent
	if kind == contextValue {
		sibIndent = cur.indent
		if cur.isSeq {
			// keys of the sequence-item mapping sit at child indent, not dash indent
			sibIndent = cur.indent
		}
	}

	keys, values := siblingKeys(lines, lineIdx, sibIndent, kind)
	replaceKey := !cur.empty && cur.colonCol >= 0 && col <= cur.colonCol &&
		(kind == contextKey || kind == contextSeqItem)
	if replaceKey && cur.key != "" {
		filtered := keys[:0]
		for _, k := range keys {
			if k != cur.key {
				filtered = append(filtered, k)
			}
		}
		keys = filtered
		delete(values, cur.key)
	}
	return yamlContext{
		Path:          path,
		Kind:          kind,
		Indent:        indent,
		SiblingKeys:   keys,
		SiblingValues: values,
		HasDashOnLine: cur.isSeq,
		ReplaceKey:    replaceKey,
		KeyCol:        cur.keyCol,
		ColonCol:      cur.colonCol,
	}
}

func buildStack(lines []string, lineIdx int) ([]frame, map[int]int) {
	stack := make([]frame, 0, 8)
	seqCounts := map[int]int{}

	push := func(ind int, seg pathSeg) {
		for len(stack) > 0 {
			top := stack[len(stack)-1]
			if top.indent > ind {
				stack = stack[:len(stack)-1]
				continue
			}
			if top.indent == ind && (seg.Index != nil || top.seg.Index != nil) {
				// Sequence items share indent with their mapping key:
				//   steps:
				//   - print: ...
				// Keep the key; replace a previous item at this indent.
				if top.seg.Index != nil {
					stack = stack[:len(stack)-1]
					continue
				}
				if seg.Index != nil {
					break
				}
			}
			if top.indent >= ind {
				stack = stack[:len(stack)-1]
				continue
			}
			break
		}
		stack = append(stack, frame{indent: ind, seg: seg})
	}

	for i := 0; i < lineIdx; i++ {
		pl := parseYAMLLine(lines[i])
		if pl.empty {
			continue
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
			keys, vals := sequenceItemKeys(lines, i)
			push(pl.indent, pathSeg{Index: &ii, Keys: keys, Values: vals})
			// `- key:` is both a sequence item and a mapping key. Nest the key
			// just inside the dash indent so children (another `-` or nested
			// props) walk into that property regardless of which schema it is.
			if pl.key != "" && !pl.hasValue {
				// Nest at the key column so item-level siblings (same indent as
				// `exists:` / `inject_into:`) stay on the sequence-item mapping,
				// while deeper keys (`project_path:`) still walk into PathChoice.
				push(seqBareKeyIndent(pl), pathSeg{Key: pl.key})
			}
			continue
		}
		if pl.key != "" {
			keys, vals := mappingChildKeys(lines, i)
			push(pl.indent, pathSeg{Key: pl.key, Keys: keys, Values: vals})
		}
	}
	return stack, seqCounts
}

func mappingChildKeys(lines []string, lineIdx int) ([]string, map[string]string) {
	if lineIdx < 0 || lineIdx >= len(lines) {
		return nil, nil
	}
	parent := parseYAMLLine(lines[lineIdx])
	if parent.key == "" {
		return nil, nil
	}
	seen := make([]string, 0)
	values := map[string]string{}
	childIndent := -1
	for i := lineIdx + 1; i < len(lines); i++ {
		pl := parseYAMLLine(lines[i])
		if pl.empty {
			continue
		}
		if pl.indent <= parent.indent {
			break
		}
		if childIndent < 0 {
			childIndent = pl.indent
		}
		if pl.indent == childIndent && pl.key != "" {
			seen = append(seen, pl.key)
			if pl.hasValue {
				values[pl.key] = pl.value
			}
		}
	}
	return seen, values
}

func siblingKeys(lines []string, lineIdx, indent int, kind contextKind) ([]string, map[string]string) {
	if kind == contextSeqItem {
		return sequenceItemKeys(lines, lineIdx)
	}

	parentIndent := -1
	start := 0
	parentSeqKey := ""
	parentSeqValue := ""
	parentSeqHasValue := false
	for i := lineIdx - 1; i >= 0; i-- {
		pl := parseYAMLLine(lines[i])
		if pl.empty {
			continue
		}
		if pl.indent < indent {
			parentIndent = pl.indent
			start = i + 1
			// `- key:` is a sibling only at the item mapping (key column),
			// not inside the key's nested value (`content:` → inner `content`).
			if pl.isSeq && pl.key != "" && indent == seqBareKeyIndent(pl) {
				parentSeqKey = pl.key
				parentSeqHasValue = pl.hasValue
				parentSeqValue = pl.value
			}
			break
		}
	}

	seen := make([]string, 0)
	values := map[string]string{}
	if parentSeqKey != "" {
		seen = append(seen, parentSeqKey)
		if parentSeqHasValue {
			values[parentSeqKey] = parentSeqValue
		}
	}
	for i := start; i < len(lines); i++ {
		pl := parseYAMLLine(lines[i])
		if pl.empty {
			continue
		}
		if pl.indent <= parentIndent && i != start {
			break
		}
		if i == lineIdx && kind != contextValue {
			continue
		}
		if pl.indent == indent && pl.key != "" && !pl.isSeq {
			seen = append(seen, pl.key)
			if pl.hasValue {
				values[pl.key] = pl.value
			}
			continue
		}
		// `- key:` on this sequence item is a sibling of nested mapping keys.
		if i == start && pl.isSeq && pl.key != "" {
			continue
		}
		if pl.isSeq && pl.key != "" && pl.indent < indent && pl.indent > parentIndent {
			seen = append(seen, pl.key)
			if pl.hasValue {
				values[pl.key] = pl.value
			}
		}
	}
	return seen, values
}

// sequenceItemKeys returns mapping keys that belong only to the sequence item
// on lineIdx (the `-` line and its nested keys). Other items and the parent
// sequence key (e.g. steps:) are not siblings for mutex filtering.
func sequenceItemKeys(lines []string, lineIdx int) ([]string, map[string]string) {
	if lineIdx < 0 || lineIdx >= len(lines) {
		return nil, nil
	}
	cur := parseYAMLLine(lines[lineIdx])
	if !cur.isSeq {
		return nil, nil
	}
	itemIndent := cur.indent
	seen := make([]string, 0)
	values := map[string]string{}
	if cur.key != "" {
		seen = append(seen, cur.key)
		if cur.hasValue {
			values[cur.key] = cur.value
		}
	}
	for i := lineIdx + 1; i < len(lines); i++ {
		pl := parseYAMLLine(lines[i])
		if pl.empty {
			continue
		}
		if pl.indent <= itemIndent {
			break
		}
		if pl.key != "" && !pl.isSeq {
			seen = append(seen, pl.key)
			if pl.hasValue {
				values[pl.key] = pl.value
			}
		}
	}
	return seen, values
}

func parseYAMLLine(line string) parsedLine {
	pl := parsedLine{colonCol: -1, dashCol: -1, keyCol: -1}
	indent := leadingSpaces(line)
	pl.indent = indent
	if indent > len(line) {
		pl.empty = true
		return pl
	}
	rest := strings.TrimRight(line[indent:], "\r")
	if strings.TrimSpace(rest) == "" || strings.HasPrefix(strings.TrimSpace(rest), "#") {
		pl.empty = true
		return pl
	}

	col := indent
	if strings.HasPrefix(rest, "-") && (len(rest) == 1 || unicode.IsSpace(rune(rest[1]))) {
		pl.isSeq = true
		pl.dashCol = col
		i := 1
		for i < len(rest) && (rest[i] == ' ' || rest[i] == '\t') {
			i++
		}
		rest = rest[i:]
		col += i
	}

	key, colonOff, ok := mappingKey(rest)
	if ok {
		pl.key = key
		pl.keyCol = col
		pl.colonCol = col + colonOff
		after := strings.TrimSpace(rest[colonOff+1:])
		if i := strings.Index(after, " #"); i >= 0 {
			after = strings.TrimSpace(after[:i])
		}
		if strings.HasPrefix(after, "#") {
			after = ""
		}
		pl.hasValue = after != ""
		pl.value = unquotePlainScalar(after)
	}
	return pl
}

func unquotePlainScalar(s string) string {
	if len(s) >= 2 {
		if (s[0] == '\'' && s[len(s)-1] == '\'') || (s[0] == '"' && s[len(s)-1] == '"') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

func seqBareKeyIndent(pl parsedLine) int {
	if pl.keyCol > pl.indent {
		return pl.keyCol
	}
	return pl.indent + 1
}

func mappingKey(s string) (key string, colonOffset int, ok bool) {
	s = strings.TrimRight(s, "\r")
	if s == "" || s[0] == '"' || s[0] == '\'' {
		return "", -1, false
	}
	for i := 0; i < len(s); i++ {
		if s[i] == '#' {
			return "", -1, false
		}
		if s[i] == ':' {
			if i+1 < len(s) && s[i+1] != ' ' && s[i+1] != '\t' {
				continue
			}
			key = strings.TrimSpace(s[:i])
			if key == "" || strings.ContainsAny(key, " \t") {
				return "", -1, false
			}
			return key, i, true
		}
	}
	return "", -1, false
}

func leadingSpaces(s string) int {
	n := 0
	for _, r := range s {
		if r == ' ' {
			n++
			continue
		}
		break
	}
	return n
}

func splitLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return strings.Split(s, "\n")
}
