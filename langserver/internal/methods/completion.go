// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package methods

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/gorutina/rutina/apidoc"
	"github.com/gorutina/rutina/rayo"
	"github.com/gorutina/rutina/rutinalib"
	"github.com/segmentio/encoding/json"
	"go.lsp.dev/jsonrpc2"
	"go.lsp.dev/protocol"
)

func (s *Session) Completion(ctx context.Context, reply jsonrpc2.Replier, req jsonrpc2.Request) error {
	var params protocol.CompletionParams
	if err := json.Unmarshal(req.Params(), &params); err != nil {
		return reply(ctx, nil, fmt.Errorf("%s: %w", jsonrpc2.ErrParse, err))
	}

	completionList := protocol.CompletionList{
		IsIncomplete: true,
		Items:        []protocol.CompletionItem{},
	}

	dir, name, _, fileURI := s.uriToLocal(params.TextDocument.URI)
	if !fileURI || !rutinalib.IsRutinaFile(name) /* && name != rutinalib.ManifestFilename */ {
		return reply(ctx, completionList, nil)
	}

	spec := rootSpecForFile(name)
	index := s.loadDir(dir)
	var src []byte
	if index != nil {
		if o := index.paths[name]; o != nil {
			src = o.openContentSnapshot()
		}
	}

	yc := resolveYAMLContext(src, params.Position)
	if yc.Kind == contextNone {
		return reply(ctx, completionList, nil)
	}
	spec, ok := walkSpec(spec, yc.Path, yc.SiblingKeys, yc.SiblingValues)
	if !ok {
		return reply(ctx, completionList, nil)
	}

	switch yc.Kind {
	case contextValue:
		completionList.Items = valueCompletions(spec)
	case contextSeqItem:
		if isMappingSpec(spec) {
			prefixDash := !yc.Flow && !yc.HasDashOnLine
			hasDash := !yc.Flow && yc.HasDashOnLine
			completionList.Items = keyCompletions(spec, yc, prefixDash, hasDash, params.Position)
		} else {
			completionList.Items = valueCompletions(spec)
			if !yc.Flow && !yc.HasDashOnLine {
				for i := range completionList.Items {
					completionList.Items[i].InsertText = "- " + completionList.Items[i].InsertText
					completionList.Items[i].FilterText = "- " + completionList.Items[i].Label
				}
			}
		}
	default:
		completionList.Items = keyCompletions(spec, yc, false, false, params.Position)
	}
	s.addCompletionDocumentation(completionList.Items, yc)
	if completionList.Items == nil {
		completionList.Items = []protocol.CompletionItem{}
	}

	return reply(ctx, completionList, nil)
}

func (s *Session) addCompletionDocumentation(items []protocol.CompletionItem, yc yamlContext) {
	for i := range items {
		keys := append(append([]string(nil), yc.SiblingKeys...), items[i].Label)
		rule := documentationRule(apidoc.Doc, yc.Path, items[i].Label, keys, yc.SiblingValues)
		doc := ""
		if rule != nil {
			doc = rule.Doc
		}
		if doc == "" {
			doc = actionDocumentation(items[i].Label)
		}
		if doc == "" {
			continue
		}
		s.cacheCompletionDocumentation(items[i], completionDocumentation{
			Description: doc,
			Detail:      items[i].Detail,
		})
		items[i].Detail = ""
	}
}

type completionDocumentation struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Detail      string `json:"detail"`
}

func (s *Session) CompletionItemResolve(ctx context.Context, reply jsonrpc2.Replier, req jsonrpc2.Request) error {
	var item protocol.CompletionItem
	if err := json.Unmarshal(req.Params(), &item); err != nil {
		return reply(ctx, nil, fmt.Errorf("%s: %w", jsonrpc2.ErrParse, err))
	}

	return reply(ctx, s.resolveCompletionItem(item), nil)
}

func (s *Session) resolveCompletionItem(item protocol.CompletionItem) protocol.CompletionItem {
	documentation, ok := s.cachedCompletionDocumentation(item)
	if !ok {
		return item
	}
	item.Detail = documentation.Detail
	item.Documentation = documentation.markupContent()
	return item
}

func (documentation completionDocumentation) markupContent() protocol.MarkupContent {
	contents := documentation.Description
	if documentation.Title != "" {
		contents = "**" + documentation.Title + "**" + prefixNewline(contents)
	}
	return protocol.MarkupContent{Kind: protocol.Markdown, Value: contents}
}

func (s *Session) cacheCompletionDocumentation(item protocol.CompletionItem, documentation completionDocumentation) {
	key, ok := completionItemKey(item)
	if !ok {
		return
	}
	s.completionDocumentationMu.Lock()
	defer s.completionDocumentationMu.Unlock()
	if s.completionDocumentation == nil {
		s.completionDocumentation = make(map[string]completionDocumentation)
	}
	s.completionDocumentation[key] = documentation
}

func (s *Session) cachedCompletionDocumentation(item protocol.CompletionItem) (completionDocumentation, bool) {
	key, ok := completionItemKey(item)
	if !ok {
		return completionDocumentation{}, false
	}
	s.completionDocumentationMu.Lock()
	defer s.completionDocumentationMu.Unlock()
	documentation, ok := s.completionDocumentation[key]
	return documentation, ok
}

func completionItemKey(item protocol.CompletionItem) (string, bool) {
	insertText := item.InsertText
	if item.TextEdit != nil {
		insertText = item.TextEdit.NewText
	}
	encoded, err := json.Marshal(struct {
		Label      string                      `json:"label"`
		InsertText string                      `json:"insertText"`
		Kind       protocol.CompletionItemKind `json:"kind"`
	}{
		Label:      item.Label,
		InsertText: insertText,
		Kind:       item.Kind,
	})
	if err != nil {
		return "", false
	}
	return string(encoded), true
}

func walkSpec(spec *rayo.Specification, path []pathSeg, siblings []string, values map[string]string) (*rayo.Specification, bool) {
	if spec == nil {
		return nil, false
	}
	if len(path) == 0 {
		return applyDisjunctUnions(spec, values), true
	}
	seg := path[0]
	rest := path[1:]

	into := func(next *rayo.Specification) (*rayo.Specification, bool) {
		if next == nil {
			return nil, false
		}
		nextSibs, nextVals := siblings, values
		if len(seg.Keys) > 0 {
			nextSibs = seg.Keys
		}
		if len(seg.Values) > 0 {
			nextVals = seg.Values
			if len(seg.Keys) == 0 {
				nextSibs = make([]string, 0, len(seg.Values))
				for k := range seg.Values {
					nextSibs = append(nextSibs, k)
				}
			}
		}
		return walkSpec(applyDisjunctUnions(next, seg.Values), rest, nextSibs, nextVals)
	}

	if seg.Key != "" && len(rest) > 0 {
		if dep, ok := spec.GetDependent(seg.Key); ok {
			if walked, ok := into(rayo.SpecifyFromSchema(rayo.Mapping(dep))); ok {
				return walked, true
			}
		}
	}
	if next, ok := stepSpec(spec, seg); ok {
		if walked, ok := into(next); ok {
			return walked, true
		}
	}
	if seg.Index == nil && seg.Key != "" {
		var found *rayo.Specification
		okFound := false
		eachMappingSpec(spec, siblings, values, func(s *rayo.Specification) {
			if okFound {
				return
			}
			if next, ok := stepSpec(s, seg); ok {
				if walked, ok := into(next); ok {
					found, okFound = walked, true
				}
			}
			if dep, ok := s.GetDependent(seg.Key); ok && len(rest) > 0 {
				if walked, ok := into(rayo.SpecifyFromSchema(rayo.Mapping(dep))); ok {
					found, okFound = walked, true
				}
			}
		})
		if okFound {
			return found, true
		}
	}
	for _, inline := range spec.GetInline() {
		if walked, ok := walkSpec(rayo.SpecifyFromSchema(inline), path, siblings, values); ok {
			return walked, true
		}
	}
	if seg.Index == nil {
		if extra := rayo.SpecifyFromSchema(spec.GetExtraProps()); extra != nil {
			if walked, ok := into(extra); ok {
				return walked, true
			}
		}
	}
	return nil, false
}

func applyDisjunctUnions(spec *rayo.Specification, values map[string]string) *rayo.Specification {
	if spec == nil || len(values) == 0 {
		return spec
	}
	unions := spec.GetDisjunctUnions()
	if len(unions) == 0 {
		return spec
	}
	schema := (*rayo.Schema)(spec)
	changed := false
	for tag, choices := range unions {
		val, ok := values[tag]
		if !ok {
			continue
		}
		opt, ok := choices[val]
		if !ok {
			continue
		}
		schema = schema.Which(rayo.HasMappingOptions(opt))
		changed = true
	}
	if !changed {
		return spec
	}
	return rayo.SpecifyFromSchema(schema)
}

func stepSpec(spec *rayo.Specification, seg pathSeg) (*rayo.Specification, bool) {
	if spec == nil {
		return nil, false
	}
	if seg.Index != nil {
		next := rayo.SpecifyFromSchema(spec.GetItems())
		if next == nil {
			return nil, false
		}
		return next, true
	}
	if prop, ok := spec.GetProp(seg.Key); ok {
		next := rayo.SpecifyFromSchema(prop.GetValue())
		if next == nil {
			return nil, false
		}
		return next, true
	}
	if union, ok := spec.GetDisjunctUnion(seg.Key); ok {
		return disjunctTagSpec(union), true
	}
	var dynamic *rayo.Specification
	spec.GetDynamicPropsFunc(func(props *rayo.DynamicPropertySpecification) bool {
		_, matched, err := props.GetMatcher().Match(seg.Key, nil)
		if err != nil || !matched {
			return true
		}
		dynamic = rayo.SpecifyFromSchema(props.GetValue())
		return false
	})
	if dynamic != nil {
		return dynamic, true
	}
	return nil, false
}

func disjunctTagSpec(choices rayo.Choices) *rayo.Specification {
	names := make([]string, 0, len(choices))
	for name := range choices {
		names = append(names, name)
	}
	sort.Strings(names)
	return rayo.SpecifyFromSchema(rayo.Which(rayo.HasType(rayo.StringType), rayo.IsEnum(names...)))
}

func eachInlineSpec(spec *rayo.Specification, visit func(*rayo.Specification)) {
	eachMappingSpec(spec, nil, nil, visit)
}

func eachMappingSpec(spec *rayo.Specification, siblings []string, values map[string]string, visit func(*rayo.Specification)) {
	seen := make(map[*rayo.Specification]struct{})
	var walk func(*rayo.Specification)
	walk = func(s *rayo.Specification) {
		if s == nil {
			return
		}
		s = applyDisjunctUnions(s, values)
		if _, ok := seen[s]; ok {
			return
		}
		seen[s] = struct{}{}
		visit(s)
		for _, inline := range s.GetInline() {
			walk(rayo.SpecifyFromSchema(inline))
		}
		for _, name := range siblings {
			if dep, ok := s.GetDependent(name); ok {
				walk(rayo.SpecifyFromSchema(rayo.Mapping(dep)))
			}
		}
		for tag, choices := range s.GetDisjunctUnions() {
			val, ok := values[tag]
			if !ok {
				continue
			}
			if opt, ok := choices[val]; ok {
				walk(rayo.SpecifyFromSchema(rayo.Mapping(opt)))
			}
		}
	}
	walk(spec)
}

func isMappingSpec(spec *rayo.Specification) bool {
	ok := false
	eachInlineSpec(spec, func(s *rayo.Specification) {
		if s != nil && s.GetType().Has(rayo.MappingType) {
			ok = true
		}
	})
	return ok
}

func blockedMutexIDs(spec *rayo.Specification, siblings []string) map[uint32]struct{} {
	blocked := make(map[uint32]struct{})
	eachMappingSpec(spec, siblings, nil, func(s *rayo.Specification) {
		if s == nil {
			return
		}
		for _, name := range siblings {
			prop, ok := s.GetProp(name)
			if !ok || prop == nil {
				continue
			}
			for id := range prop.GetMutexIDs() {
				blocked[id] = struct{}{}
			}
		}
		s.GetDynamicPropsFunc(func(prop *rayo.DynamicPropertySpecification) bool {
			for _, name := range siblings {
				if fixed, ok := s.GetProp(name); ok && fixed != nil {
					continue
				}
				_, matched, err := prop.GetMatcher().Match(name, nil)
				if err != nil || !matched {
					continue
				}
				for id := range prop.GetMutexIDs() {
					blocked[id] = struct{}{}
				}
			}
			return true
		})
	})
	return blocked
}

func sharesMutex(prop *rayo.PropertySpecification, blocked map[uint32]struct{}) bool {
	if prop == nil || len(blocked) == 0 {
		return false
	}
	for id := range prop.GetMutexIDs() {
		if _, ok := blocked[id]; ok {
			return true
		}
	}
	return false
}

func keyCompletions(spec *rayo.Specification, yc yamlContext, prefixDash, hasDash bool, pos protocol.Position) []protocol.CompletionItem {
	siblings, values, flow := yc.SiblingKeys, yc.SiblingValues, yc.Flow
	used := make(map[string]struct{}, len(siblings))
	for _, s := range siblings {
		used[s] = struct{}{}
	}
	blocked := blockedMutexIDs(spec, siblings)
	items := make([]protocol.CompletionItem, 0)
	seen := make(map[string]struct{})
	emit := func(name string, value *rayo.Specification, req bool) {
		if _, skip := used[name]; skip {
			return
		}
		if _, dup := seen[name]; dup {
			return
		}
		seen[name] = struct{}{}
		onDash := !flow && (prefixDash || hasDash)
		insert := insertText(name, value, flow, onDash)
		if yc.ReplaceKey {
			insert = escapeSnippet(name)
		}
		filter, startChar, endChar, insert := keyedInsertRange(yc, prefixDash, hasDash, pos, name, insert)
		items = append(items, protocol.CompletionItem{
			Label: name,
			Kind:  protocol.CompletionItemKindProperty,
			Detail: func() string {
				typ := ""
				if value != nil {
					typ = value.GetType().String()
				}
				if req {
					if typ == "" {
						return "(required)"
					}
					return typ + " (required)"
				}
				return typ
			}(),
			FilterText:       filter,
			InsertText:       insert,
			TextEdit:         keyedTextEdit(pos, startChar, endChar, insert),
			InsertTextFormat: protocol.InsertTextFormatSnippet,
			InsertTextMode:   protocol.InsertTextModeAdjustIndentation,
			SortText: func() string {
				if req {
					return "0_" + name
				}
				return "1_" + name
			}(),
		})
	}
	eachMappingSpec(spec, siblings, values, func(s *rayo.Specification) {
		if s == nil {
			return
		}
		for tag, choices := range s.GetDisjunctUnions() {
			emit(tag, disjunctTagSpec(choices), true)
		}
		s.GetPropsFunc(func(name string, prop *rayo.PropertySpecification) bool {
			if sharesMutex(prop, blocked) {
				return true
			}
			emit(name, rayo.SpecifyFromSchema(prop.GetValue()), prop.IsRequired())
			return true
		})
		var extra *rayo.Specification
		s.GetDynamicPropsFunc(func(prop *rayo.DynamicPropertySpecification) bool {
			if sharesMutexIDs(prop.GetMutexIDs(), blocked) {
				return true
			}
			if extra == nil {
				extra = rayo.SpecifyFromSchema(prop.GetValue())
			}
			return true
		})
		if ep := s.GetExtraProps(); ep != nil {
			extra = rayo.SpecifyFromSchema(ep)
		}
		if extra != nil {
			if _, dup := seen["${1:name}"]; !dup {
				seen["${1:name}"] = struct{}{}
				onDash := !flow && (prefixDash || hasDash)
				insert := strings.Replace(dynamicPropInsert("__dyn__", extra, flow, onDash), "__dyn__", "${1:name}", 1)
				if yc.ReplaceKey {
					insert = "${1:name}"
				}
				filter, startChar, endChar, insert := keyedInsertRange(yc, prefixDash, hasDash, pos, "name", insert)
				items = append(items, protocol.CompletionItem{
					Label:            "name",
					Kind:             protocol.CompletionItemKindSnippet,
					Detail:           extra.GetType().String(),
					FilterText:       filter,
					InsertText:       insert,
					TextEdit:         keyedTextEdit(pos, startChar, endChar, insert),
					InsertTextFormat: protocol.InsertTextFormatSnippet,
					InsertTextMode:   protocol.InsertTextModeAdjustIndentation,
					SortText:         "2_name",
				})
			}
		}
	})
	return items
}

func sharesMutexIDs(ids map[uint32]struct{}, blocked map[uint32]struct{}) bool {
	for id := range ids {
		if _, ok := blocked[id]; ok {
			return true
		}
	}
	return false
}

func valueCompletions(spec *rayo.Specification) []protocol.CompletionItem {
	if spec == nil {
		return []protocol.CompletionItem{}
	}
	if spec.GetType().Has(rayo.BooleanType) {
		return []protocol.CompletionItem{
			enumValueItem("true"),
			enumValueItem("false"),
		}
	}
	if enum := spec.GetEnum(); len(enum) != 0 {
		items := make([]protocol.CompletionItem, 0, len(enum))
		for _, choice := range enum {
			items = append(items, enumValueItem(choice))
		}
		return items
	}
	return []protocol.CompletionItem{}
}

func enumValueItem(value string) protocol.CompletionItem {
	return protocol.CompletionItem{
		Label:            value,
		Kind:             protocol.CompletionItemKindValue,
		InsertText:       escapeSnippet(value),
		InsertTextFormat: protocol.InsertTextFormatSnippet,
		InsertTextMode:   protocol.InsertTextModeAsIs,
	}
}

func hasNonNullScalar(t rayo.SchemaType) bool {
	return t.Has(rayo.ScalarType) && (t &^ rayo.NullType).Has(rayo.ScalarType)
}

func isOpenMapping(spec *rayo.Specification) bool {
	if spec == nil {
		return false
	}
	if spec.GetExtraProps() != nil {
		return true
	}
	open := false
	spec.GetDynamicPropsFunc(func(*rayo.DynamicPropertySpecification) bool {
		open = true
		return false
	})
	return open
}

func keyedInsertRange(yc yamlContext, prefixDash, hasDash bool, pos protocol.Position, name, insert string) (filter string, startChar, endChar uint32, out string) {
	filter = name
	startChar = uint32(yc.Indent)
	endChar = pos.Character
	out = insert
	if yc.ReplaceKey && !yc.Flow && yc.ColonCol >= 0 {
		if yc.KeyCol >= 0 {
			startChar = uint32(yc.KeyCol)
		}
		endChar = uint32(yc.ColonCol)
		return filter, startChar, endChar, out
	}
	if yc.Flow {
		startChar = pos.Character
		endChar = pos.Character
	} else if prefixDash || hasDash {
		out = "- " + insert
		filter = "- " + name
		if endChar < startChar {
			endChar = startChar
		}
		if hasDash && endChar <= startChar {
			endChar = startChar + 1
		}
	} else if endChar < startChar {
		endChar = startChar
	}
	return filter, startChar, endChar, out
}

func keyedTextEdit(pos protocol.Position, startChar, endChar uint32, insert string) *protocol.TextEdit {
	return &protocol.TextEdit{
		Range: protocol.Range{
			Start: protocol.Position{Line: pos.Line, Character: startChar},
			End:   protocol.Position{Line: pos.Line, Character: endChar},
		},
		NewText: insert,
	}
}

func nestedPad(onDash bool) string {
	if onDash {
		return "    "
	}
	return "  "
}

func isAnyType(t rayo.SchemaType) bool {
	return t.Has(rayo.MappingType) && t.Has(rayo.SequenceType) && t.Has(rayo.ScalarType)
}

func hasStructuredBody(spec *rayo.Specification) bool {
	if spec == nil {
		return false
	}
	found := false
	spec.GetPropsFunc(func(_ string, p *rayo.PropertySpecification) bool {
		v := rayo.SpecifyFromSchema(p.GetValue())
		if v == nil {
			return true
		}
		t := v.GetType()
		if isAnyType(t) {
			return true
		}
		if t.Has(rayo.MappingType) || t.Has(rayo.SequenceType) {
			found = true
			return false
		}
		return true
	})
	return found
}

func dynamicPropInsert(name string, value *rayo.Specification, flow, onDash bool) string {
	if flow {
		return insertText(name, value, true, false)
	}
	if value != nil && value.GetType().Has(rayo.SequenceType) && !value.GetType().Has(rayo.MappingType) {
		return escapeSnippet(name) + ":\n" + nestedPad(onDash) + "- $0"
	}
	if value != nil && hasNonNullScalar(value.GetType()) && !hasStructuredBody(value) {
		return escapeSnippet(name) + ": $0"
	}
	return escapeSnippet(name) + ":\n" + nestedPad(onDash) + "$0"
}

func insertText(name string, value *rayo.Specification, flow, onDash bool) string {
	if value == nil {
		return escapeSnippet(name) + ": $0"
	}
	t := value.GetType()
	switch {
	case t.Has(rayo.BooleanType) && !t.Has(rayo.MappingType) && !t.Has(rayo.SequenceType):
		return escapeSnippet(name) + ": ${1|true,false|}"
	case t.Has(rayo.SequenceType) && !t.Has(rayo.MappingType):
		if flow {
			return escapeSnippet(name) + ": [$0]"
		}
		return escapeSnippet(name) + ":\n" + nestedPad(onDash) + "- $0"
	case t.Has(rayo.MappingType) && (!hasNonNullScalar(t) || isOpenMapping(value)):
		if flow {
			return escapeSnippet(name) + ": {$0}"
		}
		return escapeSnippet(name) + ":\n" + nestedPad(onDash) + "$0"
	}
	if enum := value.GetEnum(); len(enum) != 0 {
		choices := make([]string, 0, len(enum))
		for _, choice := range enum {
			choices = append(choices, escapeSnippet(choice))
		}
		return escapeSnippet(name) + ": ${1|" + strings.Join(choices, ",") + "|}"
	}
	return escapeSnippet(name) + ": $0"
}

func escapeSnippet(str string) string {
	str = strings.ReplaceAll(str, "\\", "\\\\")
	str = strings.ReplaceAll(str, "$", "\\$")
	str = strings.ReplaceAll(str, "}", "\\}")
	str = strings.ReplaceAll(str, "|", "\\|")
	str = strings.ReplaceAll(str, ",", "\\,")
	return str
}
