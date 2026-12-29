// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package methods

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/expr-lang/expr/file"
	"github.com/expr-lang/expr/parser/lexer"
	"github.com/gorutina/rutina/rayo"
	"github.com/gorutina/rutina/rutinalib"
	"github.com/gorutina/rutina/values"
	"github.com/segmentio/encoding/json"
	"go.lsp.dev/jsonrpc2"
	"go.lsp.dev/protocol"
)

type semanticToken struct {
	typ    protocol.SemanticTokenTypes
	line   int
	column int
	length int
}

type semanticTokensOptions struct {
	Legend protocol.SemanticTokensLegend `json:"legend,omitempty"`
	Full   bool                          `json:"full,omitempty"`
}

var tokenTypes = []protocol.SemanticTokenTypes{
	protocol.SemanticTokenVariable,
	protocol.SemanticTokenKeyword,
	protocol.SemanticTokenNumber,
	protocol.SemanticTokenString,
	protocol.SemanticTokenOperator,
	protocol.SemanticTokenRegexp,
	protocol.SemanticTokenNamespace,
}

// Path prefixes mirrored from rutinalib.openRoot (actions_fs.go).
var pathNamespaces = []string{
	"self",
	"entry",
	"temp",
	"cwd",
	"fs_root",
	"user_home",
}

var tokenMap = map[protocol.SemanticTokenTypes]uint32{}

var exprTokenKindsToLSP = map[lexer.Kind]protocol.SemanticTokenTypes{
	lexer.Identifier: protocol.SemanticTokenVariable,
	lexer.Number:     protocol.SemanticTokenNumber,
	lexer.String:     protocol.SemanticTokenString,
	lexer.Bytes:      protocol.SemanticTokenString,
	lexer.Operator:   protocol.SemanticTokenOperator,
	lexer.Bracket:    protocol.SemanticTokenOperator,
}

func init() {
	for idx, typ := range tokenTypes {
		tokenMap[typ] = uint32(idx)
	}
}

func encodeTokens(tokens []*semanticToken) []uint32 {
	slices.SortStableFunc(tokens, func(a *semanticToken, b *semanticToken) int {
		if c := cmp.Compare(a.line, b.line); c != 0 {
			return c
		}
		return cmp.Compare(a.column, b.column)
	})
	encoded := make([]uint32, 0, len(tokens)*5)
	var prevLine, prevColumn int
	for _, t := range tokens {
		deltaLine, deltaColumn := t.line-prevLine, t.column-prevColumn
		if deltaLine > 0 {
			deltaColumn = t.column
		}
		encoded = append(encoded,
			uint32(deltaLine), uint32(deltaColumn),
			uint32(t.length),
			tokenMap[t.typ],
			0,
		)
		prevLine, prevColumn = t.line, t.column
	}
	return encoded
}

func offsetToLineCol(runes []rune, offset int) (line, col int) {
	if offset < 0 {
		offset = 0
	}
	if offset > len(runes) {
		offset = len(runes)
	}
	for i := 0; i < offset; i++ {
		if runes[i] == '\n' {
			line++
			col = 0
			continue
		}
		col++
	}
	return line, col
}

func byteIndexToRune(s string, i int) int {
	if i <= 0 {
		return 0
	}
	if i > len(s) {
		i = len(s)
	}
	return utf8.RuneCountInString(s[:i])
}

func addRangeToken(out *[]*semanticToken, runes []rune, from, to int, typ protocol.SemanticTokenTypes) {
	if from < 0 {
		from = 0
	}
	if to > len(runes) {
		to = len(runes)
	}
	if to <= from {
		return
	}
	line, col := offsetToLineCol(runes, from)
	start := from
	for i := from; i < to; i++ {
		if runes[i] == '\n' {
			if i > start {
				*out = append(*out, &semanticToken{typ: typ, line: line, column: col, length: i - start})
			}
			line++
			col = 0
			start = i + 1
		}
	}
	if to > start {
		*out = append(*out, &semanticToken{typ: typ, line: line, column: col, length: to - start})
	}
}

func addExprTokens(out *[]*semanticToken, runes []rune, base int, expr string) {
	exprTokens, err := lexer.Lex(file.NewSource(expr))
	if err != nil {
		return
	}
	valueRunes := []rune(expr)
	for _, et := range exprTokens {
		if et.Kind == lexer.EOF {
			continue
		}
		typ, ok := exprTokenKindsToLSP[et.Kind]
		if !ok {
			continue
		}
		fromOff, toOff := byteIndexToRune(expr, et.From), byteIndexToRune(expr, et.To)
		if toOff > len(valueRunes) {
			toOff = len(valueRunes)
		}
		addRangeToken(out, runes, base+fromOff, base+toOff, typ)
	}
}

func addTemplateTokens(out *[]*semanticToken, runes []rune, base int, raw string) {
	lex, err := values.NewTemplateLexer(raw, raw)
	if err != nil {
		return
	}
	for {
		tk := lex.Next()
		if tk == nil {
			break
		}
		switch tk.Type {
		case values.TemplateDelimiterStart, values.TemplateDelimiterEnd:
			addRangeToken(out, runes, base+byteIndexToRune(raw, tk.From), base+byteIndexToRune(raw, tk.To), protocol.SemanticTokenKeyword)
		case values.TemplateExpression:
			addExprTokens(out, runes, base+byteIndexToRune(raw, tk.From), tk.Value)
		}
	}
}

func isPathChoiceSpec(spec *rayo.Specification) bool {
	if spec == nil {
		return false
	}
	if spec.GetName() == "PathChoice" {
		return true
	}
	for _, inline := range spec.GetInline() {
		if isPathChoiceSpec(rayo.SpecifyFromSchema(inline)) {
			return true
		}
	}
	return false
}

func addPathNamespaceTokens(out *[]*semanticToken, runes []rune, base int, raw string, yamlQuoted bool) {
	inner, prefix := raw, 0
	if yamlQuoted {
		inner, prefix = unquoteYAMLScalar(raw)
	}
	for _, ns := range pathNamespaces {
		sep := ns + "::"
		if strings.HasPrefix(inner, sep) {
			nsLen := len([]rune(ns))
			start := base + prefix
			addRangeToken(out, runes, start, start+nsLen, protocol.SemanticTokenNamespace)
			addRangeToken(out, runes, start+nsLen, start+nsLen+2, protocol.SemanticTokenOperator)
			return
		}
	}
}

func isRegexpSpec(spec *rayo.Specification) bool {
	if spec == nil {
		return false
	}
	if spec.GetName() == "RegExp" {
		return true
	}
	for _, inline := range spec.GetInline() {
		if isRegexpSpec(rayo.SpecifyFromSchema(inline)) {
			return true
		}
	}
	return false
}

func expressionHighlight(spec *rayo.Specification) (direct bool, ok bool) {
	if spec == nil {
		return false, false
	}
	switch spec.GetName() {
	case "DirectExpression", "Condition":
		return true, true
	case "Expression", "RenderValue", "Printer", "Throwable", "DurationExpression", "NumberExpression", "PathChoice":
		return false, true
	}
	for _, m := range spec.GetCustomMatchers() {
		switch m.Criteria() {
		case "direct-expression":
			return true, true
		case "expression":
			return spec.GetName() == "DirectExpression" || spec.GetName() == "Condition", true
		case "duration":
			return false, true
		}
	}
	for _, inline := range spec.GetInline() {
		if d, found := expressionHighlight(rayo.SpecifyFromSchema(inline)); found {
			return d, true
		}
	}
	return false, false
}

type scalarSpan struct {
	start int
	end   int
}

func scalarValueSpans(line string) []scalarSpan {
	var spans []scalarSpan
	inSingle, inDouble := false, false
	flowDepth := 0
	for i := 0; i < len(line); i++ {
		c := line[i]
		if inSingle {
			if c == '\'' {
				inSingle = false
			}
			continue
		}
		if inDouble {
			if c == '"' && (i == 0 || line[i-1] != '\\') {
				inDouble = false
			}
			continue
		}
		switch c {
		case '\'':
			inSingle = true
		case '"':
			inDouble = true
		case '{', '[':
			if strings.HasPrefix(line[i:], "${{") {
				i += 2
				continue
			}
			flowDepth++
		case '}', ']':
			if flowDepth > 0 {
				flowDepth--
			}
		case ':':
			j := i + 1
			for j < len(line) && (line[j] == ' ' || line[j] == '\t') {
				j++
			}
			if j >= len(line) || line[j] == '#' {
				continue
			}
			if (line[j] == '{' || line[j] == '[') && !strings.HasPrefix(line[j:], "${{") {
				continue
			}
			end := scanScalarEnd(line, j, flowDepth > 0)
			if end > j {
				spans = append(spans, scalarSpan{start: j, end: end})
			}
		}
	}
	if len(spans) == 0 {
		if sp, ok := sequenceItemScalarSpan(line); ok {
			spans = append(spans, sp)
		}
	}
	return spans
}

func sequenceItemScalarSpan(line string) (scalarSpan, bool) {
	i := leadingSpaces(line)
	if i >= len(line) || line[i] != '-' {
		return scalarSpan{}, false
	}
	i++
	if i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
			i++
		}
	}
	if i >= len(line) || line[i] == '#' {
		return scalarSpan{}, false
	}
	if keyedSequenceItem(line, i) {
		return scalarSpan{}, false
	}
	end := scanScalarEnd(line, i, false)
	if end <= i {
		return scalarSpan{}, false
	}
	return scalarSpan{start: i, end: end}, true
}

func keyedSequenceItem(line string, i int) bool {
	if i >= len(line) {
		return false
	}
	switch line[i] {
	case '\'', '"', '|', '>', '{', '[':
		return false
	}
	if strings.HasPrefix(line[i:], "${{") {
		return false
	}
	for j := i; j < len(line); j++ {
		if line[j] == ':' {
			return true
		}
		if line[j] == ' ' || line[j] == '\t' {
			k := j
			for k < len(line) && (line[k] == ' ' || line[k] == '\t') {
				k++
			}
			return k < len(line) && line[k] == ':'
		}
	}
	return false
}

func scanScalarEnd(line string, start int, inFlow bool) int {
	if start >= len(line) {
		return start
	}
	quote := byte(0)
	if line[start] == '\'' || line[start] == '"' {
		quote = line[start]
		i := start + 1
		for i < len(line) {
			if line[i] == quote && (quote == '\'' || line[i-1] != '\\') {
				return i + 1
			}
			i++
		}
		return len(line)
	}
	i := start
	for i < len(line) {
		if strings.HasPrefix(line[i:], "${{") {
			i += 3
			if j := strings.Index(line[i:], "}}"); j >= 0 {
				i += j + 2
				continue
			}
			return len(line)
		}
		if line[i] == '#' && (i == 0 || unicode.IsSpace(rune(line[i-1]))) {
			break
		}
		if inFlow && (line[i] == ',' || line[i] == '}' || line[i] == ']') {
			break
		}
		i++
	}
	for i > start && unicode.IsSpace(rune(line[i-1])) {
		i--
	}
	return i
}

func unquoteYAMLScalar(raw string) (inner string, prefix int) {
	s := raw
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1], 1
		}
	}
	return s, 0
}

func parseBlockScalarHeader(raw string) (indent int, explicit bool, ok bool) {
	s := strings.TrimSpace(raw)
	if i := strings.Index(s, "#"); i >= 0 {
		s = strings.TrimSpace(s[:i])
	}
	if s == "" || (s[0] != '|' && s[0] != '>') {
		return 0, false, false
	}
	rest := s[1:]
	for rest != "" {
		c := rest[0]
		switch {
		case c == '+' || c == '-':
			rest = rest[1:]
		case c >= '1' && c <= '9':
			if explicit {
				return 0, false, false
			}
			indent = int(c - '0')
			explicit = true
			rest = rest[1:]
		default:
			return 0, false, false
		}
	}
	return indent, explicit, true
}

func blockScalarParentIndent(line string) int {
	ind := leadingSpaces(line)
	rest := line[ind:]
	if !strings.HasPrefix(rest, "-") {
		return ind
	}
	if len(rest) < 2 || (rest[1] != ' ' && rest[1] != '\t') {
		return ind
	}
	after := strings.TrimLeft(rest[2:], " \t")
	if after == "" || after[0] == '|' || after[0] == '>' || after[0] == '#' {
		return ind
	}
	return ind + 2
}

func specForScalar(root *rayo.Specification, yc yamlContext) (*rayo.Specification, bool) {
	spec, ok := walkSpec(root, yc.Path, yc.SiblingKeys, yc.SiblingValues)
	if ok {
		return spec, true
	}
	for n := len(yc.Path) - 1; n > 0; n-- {
		spec, ok = walkSpec(root, yc.Path[:n], yc.SiblingKeys, yc.SiblingValues)
		if !ok || spec == nil {
			continue
		}
		if isRegexpSpec(spec) {
			return spec, true
		}
		if isPathChoiceSpec(spec) {
			return spec, true
		}
		if _, isExpr := expressionHighlight(spec); isExpr {
			return spec, true
		}
	}
	return nil, false
}

func highlightScalar(out *[]*semanticToken, runes []rune, spec *rayo.Specification, base int, raw string, yamlQuoted bool) {
	if isRegexpSpec(spec) {
		inner, prefix := raw, 0
		if yamlQuoted {
			inner, prefix = unquoteYAMLScalar(raw)
		}
		addRangeToken(out, runes, base+prefix, base+prefix+len([]rune(inner)), protocol.SemanticTokenRegexp)
		return
	}
	if isPathChoiceSpec(spec) {
		addPathNamespaceTokens(out, runes, base, raw, yamlQuoted)
	}
	direct, isExpr := expressionHighlight(spec)
	if !isExpr {
		return
	}
	if direct {
		inner, prefix := raw, 0
		if yamlQuoted {
			inner, prefix = unquoteYAMLScalar(raw)
		}
		addExprTokens(out, runes, base+prefix, inner)
		return
	}
	addTemplateTokens(out, runes, base, raw)
}

func tokensForExpressions(src []byte) []*semanticToken {
	text := strings.ReplaceAll(string(src), "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	runes := []rune(text)
	root := rayo.SpecifyFromType[rutinalib.Namespace]()
	lines := strings.Split(text, "\n")
	var out []*semanticToken
	offset := 0
	skipUntil := -1
	for i, line := range lines {
		if i < skipUntil {
			offset += len([]rune(line)) + 1
			continue
		}
		for _, sp := range scalarValueSpans(line) {
			yc := resolveYAMLContext([]byte(text), protocol.Position{
				Line:      uint32(i),
				Character: uint32(sp.start),
			})
			if yc.Kind != contextValue && yc.Kind != contextSeqItem {
				continue
			}
			spec, ok := specForScalar(root, yc)
			if !ok {
				continue
			}
			raw := line[sp.start:sp.end]
			if extra, explicit, ok := parseBlockScalarHeader(raw); ok {
				bodyOff := offset + len([]rune(line)) + 1
				j := i + 1
				minIndent := -1
				if explicit {
					minIndent = blockScalarParentIndent(line) + extra
				}
				for j < len(lines) {
					body := lines[j]
					if strings.TrimSpace(body) == "" {
						bodyOff += len([]rune(body)) + 1
						j++
						continue
					}
					ind := leadingSpaces(body)
					if minIndent < 0 {
						minIndent = ind
					}
					if ind < minIndent {
						break
					}
					content := body[minIndent:]
					highlightScalar(&out, runes, spec, bodyOff+minIndent, content, false)
					bodyOff += len([]rune(body)) + 1
					j++
				}
				skipUntil = j
				continue
			}
			highlightScalar(&out, runes, spec, offset+byteIndexToRune(line, sp.start), raw, true)
		}
		offset += len([]rune(line)) + 1
	}
	return out
}

func (s *Session) SemanticTokensFull(ctx context.Context, reply jsonrpc2.Replier, req jsonrpc2.Request) error {
	var params protocol.SemanticTokensParams
	if err := json.Unmarshal(req.Params(), &params); err != nil {
		return reply(ctx, nil, fmt.Errorf("%s: %w", jsonrpc2.ErrParse, err))
	}
	dir, name, _, ok := s.uriToLocal(params.TextDocument.URI)
	if !ok {
		return reply(ctx, protocol.SemanticTokens{Data: []uint32{}}, nil)
	}
	index := s.loadDir(dir)
	var src []byte
	if index != nil {
		if o := index.paths[name]; o != nil {
			src = o.openContentSnapshot()
		}
	}
	if !rutinalib.IsRutinaFile(name) {
		return reply(ctx, protocol.SemanticTokens{Data: []uint32{}}, nil)
	}
	return reply(ctx, protocol.SemanticTokens{Data: encodeTokens(tokensForExpressions(src))}, nil)
}
