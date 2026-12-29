// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package methods

import (
	"strings"
	"testing"

	"github.com/gorutina/rutina/rayo"
	"github.com/gorutina/rutina/rutinalib"
	"github.com/gorutina/rutina/values"
	"github.com/segmentio/encoding/json"
	"go.lsp.dev/protocol"
)

func completeYAMLWith(t *testing.T, spec *rayo.Specification, src []byte, pos protocol.Position) (yamlContext, []protocol.CompletionItem) {
	t.Helper()
	yc := resolveYAMLContext(src, pos)
	spec, ok := walkSpec(spec, yc.Path, yc.SiblingKeys, yc.SiblingValues)
	if !ok {
		t.Fatalf("walkSpec failed path=%v", yc.Path)
	}
	prefixDash, hasDash := false, false
	if yc.Kind == contextSeqItem {
		prefixDash = !yc.HasDashOnLine
		hasDash = yc.HasDashOnLine
	}
	items := keyCompletions(spec, yc, prefixDash, hasDash, pos)
	return yc, items
}

func completeYAML(t *testing.T, src []byte, pos protocol.Position) (yamlContext, []protocol.CompletionItem) {
	return completeYAMLWith(t, rayo.SpecifyFromType[rutinalib.Namespace](), src, pos)
}

func itemLabels(items []protocol.CompletionItem) map[string]struct{} {
	got := make(map[string]struct{}, len(items))
	for _, it := range items {
		got[it.Label] = struct{}{}
	}
	return got
}

func TestCompletionDocumentation(t *testing.T) {
	session := &Session{}
	items := []protocol.CompletionItem{{Label: "macros", Detail: "mapping"}}
	session.addCompletionDocumentation(items, yamlContext{})

	if items[0].Documentation != nil {
		t.Fatalf("documentation = %#v", items[0].Documentation)
	}
	if items[0].Data != nil {
		t.Fatalf("data = %#v", items[0].Data)
	}
	encoded, err := json.Marshal(items[0])
	if err != nil {
		t.Fatal(err)
	}
	var item protocol.CompletionItem
	if err := json.Unmarshal(encoded, &item); err != nil {
		t.Fatal(err)
	}
	resolved := session.resolveCompletionItem(item)
	documentation, ok := resolved.Documentation.(protocol.MarkupContent)
	if !ok {
		t.Fatalf("documentation = %#v", resolved.Documentation)
	}
	if documentation.Value != "Macros are pure functions that can be called in any expression to compute a value:\n\n```c\nmacro(\"macro_name\", param1, param2)\n```\n\nSee properties on an individual macro to learn more." {
		t.Errorf("documentation = %q", documentation.Value)
	}
	if items[0].Detail != "" {
		t.Errorf("detail = %q", items[0].Detail)
	}
	if resolved.Detail != "mapping" {
		t.Errorf("resolved detail = %q", resolved.Detail)
	}
}

func TestCompletionActionDocumentation(t *testing.T) {
	session := &Session{}
	items := []protocol.CompletionItem{{Label: "sleep", Detail: "action"}}
	session.addCompletionDocumentation(items, yamlContext{})
	resolved := session.resolveCompletionItem(items[0])
	documentation, ok := resolved.Documentation.(protocol.MarkupContent)
	if !ok {
		t.Fatalf("documentation = %#v", resolved.Documentation)
	}
	if documentation.Value != actionDocumentation("sleep") {
		t.Fatalf("documentation = %q", documentation.Value)
	}
	if !strings.Contains(documentation.Value, "Atom sleep blocks") {
		t.Fatalf("documentation = %q", documentation.Value)
	}
}

func TestKeyCompletionsIncludeInlinedActions(t *testing.T) {
	idx := 0
	spec, ok := walkSpec(rayo.SpecifyFromType[rutinalib.Namespace](), []pathSeg{
		{Key: "routines"},
		{Key: "init"},
		{Key: "steps"},
		{Index: &idx},
	}, nil, nil)
	if !ok {
		t.Fatal("walkSpec failed")
	}
	items := keyCompletions(spec, yamlContext{}, true, false, protocol.Position{})
	got := map[string]struct{}{}
	for _, it := range items {
		got[it.Label] = struct{}{}
	}
	for _, want := range []string{"print", "var", "if", "pipe"} {
		if _, ok := got[want]; !ok {
			t.Errorf("missing %q in %v", want, keys(got))
		}
	}
	if _, ok := got["reduce"]; ok {
		t.Errorf("dependent prop reduce should not be suggested")
	}

	var inj, ej *protocol.CompletionItem
	for i := range items {
		switch items[i].Label {
		case "inject_into":
			inj = &items[i]
		case "eject_from":
			ej = &items[i]
		}
	}
	if inj == nil || ej == nil {
		t.Fatalf("missing path actions inj=%v ej=%v", inj != nil, ej != nil)
	}
	if inj.Detail != ej.Detail {
		t.Errorf("detail inject_into=%q eject_from=%q", inj.Detail, ej.Detail)
	}
	want := "string or mapping (required)"
	if inj.Detail != want {
		t.Errorf("detail=%q want %q", inj.Detail, want)
	}
	if inj.TextEdit == nil || ej.TextEdit == nil || inj.TextEdit.NewText != "- inject_into: $0" || ej.TextEdit.NewText != "- eject_from: $0" {
		t.Errorf("insert inject_into=%v eject_from=%v", inj.TextEdit, ej.TextEdit)
	}
}

func TestFlowSequenceItemCompletions(t *testing.T) {
	src := []byte("routines:\n  init:\n    steps: [{print: hi}, {]\n")
	yc, items := completeYAML(t, src, protocol.Position{Line: 2, Character: 26})
	if !yc.Flow || yc.Kind != contextKey {
		t.Fatalf("kind=%v flow=%v path=%v", yc.Kind, yc.Flow, yc.Path)
	}
	got := itemLabels(items)
	for _, it := range items {
		if it.TextEdit != nil && it.TextEdit.Range.Start.Character != 26 {
			t.Errorf("%s start=%d want cursor insert", it.Label, it.TextEdit.Range.Start.Character)
		}
	}
	for _, want := range []string{"print", "pipe", "var"} {
		if _, ok := got[want]; !ok {
			t.Errorf("missing %q in %v", want, keys(got))
		}
	}
	for _, it := range items {
		if it.TextEdit == nil {
			continue
		}
		if strings.Contains(it.TextEdit.NewText, "\n") {
			t.Errorf("%s block snippet in flow: %q", it.Label, it.TextEdit.NewText)
		}
		switch it.Label {
		case "catch":
			if it.TextEdit.NewText != "catch: [$0]" {
				t.Errorf("catch insert=%q", it.TextEdit.NewText)
			}
		case "async":
			if it.TextEdit.NewText != "async: [$0]" {
				t.Errorf("async insert=%q", it.TextEdit.NewText)
			}
		}
	}
}

func TestEmptyLineAtSameIndentAsOuterStepsIsSeqItem(t *testing.T) {
	src := []byte("" +
		"routines:\n" +
		"  init:\n" +
		"    steps:\n" +
		"    - var: init_filename\n" +
		"      value: MUST_INIT\n" +
		"\n")
	yc, items := completeYAML(t, src, protocol.Position{Line: 5, Character: 4})
	if yc.Kind != contextSeqItem {
		t.Fatalf("kind=%v path=%v want seq item", yc.Kind, yc.Path)
	}
	got := itemLabels(items)
	for _, extra := range []string{"aliases", "flags"} {
		if _, ok := got[extra]; ok {
			t.Errorf("routine key %q should not appear at outer steps, got %v", extra, keys(got))
		}
	}
	for _, want := range []string{"print", "pipe", "inject_into"} {
		if _, ok := got[want]; !ok {
			t.Errorf("missing action %q, got %v", want, keys(got))
		}
	}
}

func TestNewSequenceItemDoesNotInheritOtherItemMutex(t *testing.T) {
	src := []byte("" +
		"routines:\n" +
		"  init:\n" +
		"    steps:\n" +
		"    - var: init_filename\n" +
		"      value: MUST_INIT\n" +
		"    - \n")
	yc, items := completeYAML(t, src, protocol.Position{Line: 5, Character: 6})
	if yc.Kind != contextSeqItem {
		t.Fatalf("kind=%v", yc.Kind)
	}
	if len(yc.SiblingKeys) != 0 {
		t.Fatalf("siblings=%v want none", yc.SiblingKeys)
	}
	got := itemLabels(items)
	for _, want := range []string{"print", "pipe", "inject_into", "if", "var"} {
		if _, ok := got[want]; !ok {
			t.Errorf("missing action %q, got %v", want, keys(got))
		}
	}
	for _, it := range items {
		if it.Label != "pipe" {
			continue
		}
		want := "- pipe:\n    - $0"
		if it.TextEdit == nil || it.TextEdit.NewText != want {
			t.Errorf("pipe insert=%q want %q", it.TextEdit.NewText, want)
		}
		if it.InsertTextMode != protocol.InsertTextModeAdjustIndentation {
			t.Errorf("pipe insertTextMode=%v want adjustIndentation", it.InsertTextMode)
		}
	}
}

func TestCompletionUnderSameLineSequenceKey(t *testing.T) {
	src := []byte("" +
		"routines:\n" +
		"  init:\n" +
		"    steps:\n" +
		"    - async:\n" +
		"      - \n")
	_, items := completeYAML(t, src, protocol.Position{Line: 4, Character: 8})
	got := itemLabels(items)
	for _, want := range []string{"print", "pipe", "var", "if"} {
		if _, ok := got[want]; !ok {
			t.Errorf("missing action %q, got %v", want, keys(got))
		}
	}
}

func TestCompletionAbovePathChoiceIsItemMapping(t *testing.T) {
	src := []byte("" +
		"routines:\n" +
		"  init:\n" +
		"    steps:\n" +
		"    - inject_into:\n" +
		"        project_path: x\n" +
		"      \n")
	_, items := completeYAML(t, src, protocol.Position{Line: 5, Character: 6})
	got := itemLabels(items)
	for _, blocked := range []string{"relative_path", "app_path", "workdir_path", "host_path", "project_path"} {
		if _, ok := got[blocked]; ok {
			t.Errorf("path choice %q leaked onto inject_into item, got %v", blocked, keys(got))
		}
	}

	nested := []byte("" +
		"routines:\n" +
		"  init:\n" +
		"    steps:\n" +
		"    - pipe:\n" +
		"        - exists:\n" +
		"            project_path: y\n" +
		"          \n")
	_, items = completeYAML(t, nested, protocol.Position{Line: 6, Character: 10})
	got = itemLabels(items)
	for _, blocked := range []string{"relative_path", "app_path", "workdir_path", "host_path", "project_path"} {
		if _, ok := got[blocked]; ok {
			t.Errorf("path choice %q leaked onto exists item, got %v", blocked, keys(got))
		}
	}
}

func TestKeyCompletionsHideMutexSiblings(t *testing.T) {
	idx := 0
	spec, ok := walkSpec(rayo.SpecifyFromType[rutinalib.Namespace](), []pathSeg{
		{Key: "routines"},
		{Key: "init"},
		{Key: "steps"},
		{Index: &idx},
	}, nil, nil)
	if !ok {
		t.Fatal("walkSpec failed")
	}
	items := keyCompletions(spec, yamlContext{SiblingKeys: []string{"print"}, Indent: 4}, true, false, protocol.Position{Character: 4})
	got := map[string]struct{}{}
	for _, it := range items {
		got[it.Label] = struct{}{}
	}
	for _, blocked := range []string{"print", "pipe", "inject_into", "eject_from"} {
		if _, ok := got[blocked]; ok {
			t.Errorf("mutex sibling %q should not be suggested, got %v", blocked, keys(got))
		}
	}
	for _, want := range []string{"if", "catch", "send_to"} {
		if _, ok := got[want]; !ok {
			t.Errorf("non-mutex option %q missing, got %v", want, keys(got))
		}
	}
	if _, ok := got["reduce"]; ok {
		t.Errorf("dependent prop reduce should not appear without for")
	}
	var catch *protocol.CompletionItem
	for i := range items {
		if items[i].Label == "catch" {
			catch = &items[i]
			break
		}
	}
	if catch == nil {
		t.Fatal("missing catch")
	}
	wantInsert := "- catch:\n    - $0"
	if catch.TextEdit == nil || catch.TextEdit.NewText != wantInsert {
		t.Errorf("catch textEdit=%v", catch.TextEdit)
	}
	if catch.TextEdit.Range.Start.Character != 4 {
		t.Errorf("catch textEdit start col=%d want 4", catch.TextEdit.Range.Start.Character)
	}
	if catch.InsertTextMode != protocol.InsertTextModeAdjustIndentation {
		t.Errorf("catch insertTextMode=%v want adjustIndentation", catch.InsertTextMode)
	}
}

func TestKeyCompletionsHideRoutineAndActionMutexSiblings(t *testing.T) {
	for _, test := range []struct {
		name    string
		src     string
		blocked []string
	}{
		{
			name: "routine blocks actions",
			src: "" +
				"routines:\n" +
				"  init:\n" +
				"    steps:\n" +
				"      - routines.other: {}\n" +
				"        \n",
			blocked: []string{"print", "pipe", "name"},
		},
		{
			name: "action blocks routine",
			src: "" +
				"routines:\n" +
				"  init:\n" +
				"    steps:\n" +
				"      - print: hello\n" +
				"        \n",
			blocked: []string{"name"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, items := completeYAML(t, []byte(test.src), protocol.Position{Line: 4, Character: 8})
			got := itemLabels(items)
			for _, name := range test.blocked {
				if _, ok := got[name]; ok {
					t.Errorf("mutex sibling %q should not be suggested, got %v", name, keys(got))
				}
			}
		})
	}
}

func TestInjectIntoMatchDependentsSuggestMode(t *testing.T) {
	src := []byte("" +
		"routines:\n" +
		"  init:\n" +
		"    steps:\n" +
		"      - inject_into:\n" +
		"          project_path: x.yaml\n" +
		"        match: 'foo'\n" +
		"        text: y\n" +
		"        group: 1\n" +
		"        \n")
	yc, items := completeYAML(t, src, protocol.Position{Line: 8, Character: 8})
	if yc.Kind != contextKey {
		t.Fatalf("kind=%v path=%v siblings=%v", yc.Kind, yc.Path, yc.SiblingKeys)
	}
	got := itemLabels(items)
	for _, want := range []string{"mode", "entire_line"} {
		if _, ok := got[want]; !ok {
			t.Errorf("missing dependent %q, got %v", want, keys(got))
		}
	}
	if _, ok := got["line"]; ok {
		t.Errorf("mutex sibling line should not appear with match, got %v", keys(got))
	}
}

func TestInjectIntoModeValueCompletions(t *testing.T) {
	src := []byte("" +
		"routines:\n" +
		"  init:\n" +
		"    steps:\n" +
		"      - inject_into:\n" +
		"          project_path: x.yaml\n" +
		"        match: 'foo'\n" +
		"        text: y\n" +
		"        group: 1\n" +
		"        mode: \n")
	yc := resolveYAMLContext(src, protocol.Position{Line: 8, Character: 14})
	if yc.Kind != contextValue {
		t.Fatalf("kind=%v path=%v", yc.Kind, yc.Path)
	}
	spec, ok := walkSpec(rayo.SpecifyFromType[rutinalib.Namespace](), yc.Path, yc.SiblingKeys, yc.SiblingValues)
	if !ok {
		t.Fatalf("walkSpec failed path=%v siblings=%v", yc.Path, yc.SiblingKeys)
	}
	got := itemLabels(valueCompletions(spec))
	for _, want := range []string{"before", "after", "self"} {
		if _, ok := got[want]; !ok {
			t.Errorf("missing mode %q, got %v", want, keys(got))
		}
	}
}

func TestCatchSequenceItemCompletesActions(t *testing.T) {
	src := []byte("" +
		"routines:\n" +
		"  init:\n" +
		"    steps:\n" +
		"    - compute: 1+1\n" +
		"      catch:\n" +
		"        -\n")
	yc, items := completeYAML(t, src, protocol.Position{Line: 5, Character: 8})
	if yc.Kind != contextSeqItem {
		t.Fatalf("kind=%v want seq item", yc.Kind)
	}
	got := itemLabels(items)
	for _, want := range []string{"print", "pipe", "var", "catch"} {
		if _, ok := got[want]; !ok {
			t.Errorf("missing %q, got %v", want, keys(got))
		}
	}
	var printItem *protocol.CompletionItem
	for i := range items {
		if items[i].Label == "print" {
			printItem = &items[i]
			break
		}
	}
	if printItem == nil {
		t.Fatal("missing print")
	}
	if printItem.FilterText != "- print" {
		t.Errorf("print filterText=%q want %q", printItem.FilterText, "- print")
	}

	src2 := []byte("" +
		"routines:\n" +
		"  init:\n" +
		"    steps:\n" +
		"    - compute: 1+1\n" +
		"      catch:\n" +
		"        - print: x\n" +
		"        -\n")
	yc2, items2 := completeYAML(t, src2, protocol.Position{Line: 6, Character: 8})
	if yc2.Kind != contextSeqItem {
		t.Fatalf("second item kind=%v", yc2.Kind)
	}
	if len(yc2.SiblingKeys) != 0 {
		t.Fatalf("siblings=%v want none (other catch items are not mutex siblings)", yc2.SiblingKeys)
	}
	got2 := itemLabels(items2)
	if _, ok := got2["print"]; !ok {
		t.Errorf("print missing on second empty catch item, got %v", keys(got2))
	}
}

func TestDisjunctUnionPromptType(t *testing.T) {
	src := []byte("" +
		"routines:\n" +
		"  init:\n" +
		"    steps:\n" +
		"    - form:\n" +
		"      - type: input\n" +
		"        \n")
	yc, items := completeYAML(t, src, protocol.Position{Line: 5, Character: 8})
	if yc.Kind != contextKey {
		t.Fatalf("kind=%v path=%v siblings=%v values=%v", yc.Kind, yc.Path, yc.SiblingKeys, yc.SiblingValues)
	}
	if yc.SiblingValues["type"] != "input" {
		t.Fatalf("type value=%q", yc.SiblingValues["type"])
	}
	got := itemLabels(items)
	for _, want := range []string{"key", "prompt", "default"} {
		if _, ok := got[want]; !ok {
			t.Errorf("missing choice prop %q, got %v", want, keys(got))
		}
	}
	if _, ok := got["type"]; ok {
		t.Errorf("type already present, got %v", keys(got))
	}

	srcTag := []byte("" +
		"routines:\n" +
		"  init:\n" +
		"    steps:\n" +
		"    - form:\n" +
		"      - \n")
	_, tagItems := completeYAML(t, srcTag, protocol.Position{Line: 4, Character: 8})
	gotTag := itemLabels(tagItems)
	if _, ok := gotTag["type"]; !ok {
		t.Errorf("missing union tag type, got %v", keys(gotTag))
	}
	var typeInsert string
	for _, it := range tagItems {
		if it.Label == "type" {
			typeInsert = it.InsertText
			break
		}
	}
	if !strings.Contains(typeInsert, "${1|") || !strings.Contains(typeInsert, "input") {
		t.Errorf("type insert=%q want enum snippet with choices", typeInsert)
	}
}

func TestFormGroupFieldsEmptyItem(t *testing.T) {
	src := []byte("" +
		"routines:\n" +
		"  init:\n" +
		"    steps:\n" +
		"      - form:\n" +
		"        - type: group\n" +
		"          fields:\n" +
		"            - \n")
	yc, items := completeYAML(t, src, protocol.Position{Line: 6, Character: 14})
	if yc.Kind != contextSeqItem {
		t.Fatalf("kind=%v path=%v", yc.Kind, yc.Path)
	}
	got := itemLabels(items)
	if _, ok := got["type"]; !ok {
		t.Errorf("missing type on empty fields item, got %v", keys(got))
	}
}

func TestDynamicPropKeyPlaceholder(t *testing.T) {
	src := []byte("routines:\n  \n")
	_, items := completeYAML(t, src, protocol.Position{Line: 1, Character: 2})
	var snippet *protocol.CompletionItem
	for i := range items {
		if items[i].Kind == protocol.CompletionItemKindSnippet {
			snippet = &items[i]
			break
		}
	}
	if snippet == nil {
		t.Fatal("missing dynamic-prop snippet under routines")
	}
	if !strings.Contains(snippet.InsertText, "${1:name}") {
		t.Errorf("insert=%q want key placeholder ${1:name}", snippet.InsertText)
	}
	if !strings.Contains(snippet.InsertText, ":\n  $0") {
		t.Errorf("insert=%q want value cursor on next line", snippet.InsertText)
	}
	if strings.Contains(snippet.InsertText, ": $0") {
		t.Errorf("insert=%q must not put $0 on the key line", snippet.InsertText)
	}
}

func TestInsertTextNullableMappingAndSequence(t *testing.T) {
	mapSpec := rayo.SpecifyFromType[values.Mapping[string]]()
	if got := insertText("aliases", mapSpec, false, false); got != "aliases:\n  $0" {
		t.Errorf("nullable mapping insert=%q", got)
	}
	seqSpec := rayo.SpecifyFromType[values.Sequence[string]]()
	if got := insertText("catch", seqSpec, false, false); got != "catch:\n  - $0" {
		t.Errorf("nullable sequence insert=%q", got)
	}
	if got := insertText("pipe", seqSpec, false, true); got != "pipe:\n    - $0" {
		t.Errorf("sequence on dash insert=%q", got)
	}
	union := rayo.SpecifyFromSchema(rayo.Which(rayo.HasType(rayo.MappingType | rayo.StringType)))
	if got := insertText("inject_into", union, false, false); got != "inject_into: $0" {
		t.Errorf("mapping+string insert=%q", got)
	}
	dyn := rayo.SpecifyFromType[values.MapDynamic[any]]()
	if got := insertText("options", dyn, false, false); got != "options:\n  $0" {
		t.Errorf("map-dynamic insert=%q", got)
	}
}

func TestIncludeOptionsMappingSnippet(t *testing.T) {
	src := []byte("" +
		"namespaces:\n" +
		"  name:\n" +
		"    source: ./folder\n" +
		"    \n")
	_, items := completeYAML(t, src, protocol.Position{Line: 3, Character: 4})
	var options *protocol.CompletionItem
	for i := range items {
		if items[i].Label == "options" {
			options = &items[i]
			break
		}
	}
	if options == nil {
		t.Fatalf("missing options, got %v", itemLabels(items))
	}
	if options.InsertText != "options:\n  $0" {
		t.Errorf("options insert=%q", options.InsertText)
	}
}

func TestIncludeOptionValueOnSameLine(t *testing.T) {
	src := []byte("" +
		"namespaces:\n" +
		"  name:\n" +
		"    source: ./folder\n" +
		"    options:\n" +
		"      \n")
	_, items := completeYAML(t, src, protocol.Position{Line: 4, Character: 6})
	var snippet *protocol.CompletionItem
	for i := range items {
		if items[i].Kind == protocol.CompletionItemKindSnippet {
			snippet = &items[i]
			break
		}
	}
	if snippet == nil {
		t.Fatalf("missing option-key snippet, got %v", itemLabels(items))
	}
	if snippet.InsertText != "${1:name}: $0" {
		t.Errorf("option insert=%q want same-line value", snippet.InsertText)
	}

	srcRoot := []byte("options:\n  \n")
	_, rootItems := completeYAML(t, srcRoot, protocol.Position{Line: 1, Character: 2})
	snippet = nil
	for i := range rootItems {
		if rootItems[i].Kind == protocol.CompletionItemKindSnippet {
			snippet = &rootItems[i]
			break
		}
	}
	if snippet == nil {
		t.Fatalf("missing root option-key snippet, got %v", itemLabels(rootItems))
	}
	if snippet.InsertText != "${1:name}: $0" {
		t.Errorf("root option insert=%q want same-line value", snippet.InsertText)
	}
}

func TestNamespaceDynamicGoesToNextLine(t *testing.T) {
	src := []byte("namespaces:\n  \n")
	_, items := completeYAML(t, src, protocol.Position{Line: 1, Character: 2})
	var snippet *protocol.CompletionItem
	for i := range items {
		if items[i].Kind == protocol.CompletionItemKindSnippet {
			snippet = &items[i]
			break
		}
	}
	if snippet == nil {
		t.Fatalf("missing namespace snippet, got %v", itemLabels(items))
	}
	if snippet.InsertText != "${1:name}:\n  $0" {
		t.Errorf("namespace insert=%q want next-line mapping body", snippet.InsertText)
	}
}

func TestNestedPrintContentCompletions(t *testing.T) {
	src := []byte("" +
		"routines:\n" +
		"  test:\n" +
		"    pipe:\n" +
		"      - print:\n" +
		"          - content:\n" +
		"              \n")
	yc, items := completeYAML(t, src, protocol.Position{Line: 5, Character: 14})
	if yc.Kind != contextKey {
		t.Fatalf("kind=%v path=%v siblings=%v", yc.Kind, yc.Path, yc.SiblingKeys)
	}
	got := itemLabels(items)
	if _, ok := got["content"]; !ok {
		t.Errorf("missing content in %v siblings=%v", keys(got), yc.SiblingKeys)
	}
	if _, ok := got["style"]; !ok {
		t.Errorf("missing style in %v", keys(got))
	}
}

func TestPrintStyleBlockCompletions(t *testing.T) {
	src := []byte("" +
		"routines:\n" +
		"  init:\n" +
		"    steps:\n" +
		"      - print: Green\n" +
		"        style:\n" +
		"          foreground: green\n" +
		"          \n")
	yc, items := completeYAML(t, src, protocol.Position{Line: 6, Character: 10})
	if yc.Kind != contextKey {
		t.Fatalf("kind=%v path=%v", yc.Kind, yc.Path)
	}
	got := itemLabels(items)
	for _, want := range []string{"background", "bold", "italic", "underline"} {
		if _, ok := got[want]; !ok {
			t.Errorf("missing %q in %v", want, keys(got))
		}
	}
	if _, ok := got["foreground"]; ok {
		t.Errorf("existing sibling foreground should not be suggested")
	}
}

func TestReplaceExistingKeyKeepsColon(t *testing.T) {
	src := []byte("" +
		"routines:\n" +
		"  init:\n" +
		"    steps:\n" +
		"      - print: hello\n")
	yc, items := completeYAML(t, src, protocol.Position{Line: 3, Character: 10})
	if !yc.ReplaceKey {
		t.Fatalf("ReplaceKey=false kind=%v path=%v", yc.Kind, yc.Path)
	}
	var catch *protocol.CompletionItem
	for i := range items {
		if items[i].Label == "catch" {
			catch = &items[i]
			break
		}
	}
	if catch == nil {
		t.Fatalf("missing catch, got %v", itemLabels(items))
	}
	if catch.InsertText != "catch" {
		t.Errorf("insert=%q want key only", catch.InsertText)
	}
	if catch.TextEdit == nil || strings.Contains(catch.TextEdit.NewText, ":") {
		t.Errorf("textEdit=%v should not include colon", catch.TextEdit)
	}
	if catch.TextEdit != nil && catch.TextEdit.Range.End.Character != uint32(yc.ColonCol) {
		t.Errorf("replace end=%d want colon col %d", catch.TextEdit.Range.End.Character, yc.ColonCol)
	}
}

func TestRoutineElseSequenceCompletions(t *testing.T) {
	src := []byte("" +
		"routines:\n" +
		"  test2:\n" +
		"    flags:\n" +
		"      cond: bool\n" +
		"    if: 'flags.cond'\n" +
		"    else:\n" +
		"      - \n")
	yc, items := completeYAML(t, src, protocol.Position{Line: 6, Character: 8})
	if yc.Kind != contextSeqItem {
		t.Fatalf("kind=%v path=%v", yc.Kind, yc.Path)
	}
	got := itemLabels(items)
	for _, want := range []string{"print", "pipe", "var", "return"} {
		if _, ok := got[want]; !ok {
			t.Errorf("missing %q in %v path=%v", want, keys(got), yc.Path)
		}
	}
}

func TestSequenceSnippetUsesRelativeIndent(t *testing.T) {
	src := []byte("namespaces:\n  main:\n    lay\n")
	yc, items := completeYAML(t, src, protocol.Position{Line: 2, Character: 7})
	if yc.Indent != 4 {
		t.Fatalf("indent=%d", yc.Indent)
	}
	layers := findItem(t, items, "layers")
	if layers.TextEdit == nil || layers.TextEdit.NewText != "layers:\n  - $0" {
		t.Fatalf("insert=%v", layers.TextEdit)
	}
	if layers.TextEdit.Range.Start.Character != 4 {
		t.Fatalf("start col=%d want 4", layers.TextEdit.Range.Start.Character)
	}
	if layers.InsertTextMode != protocol.InsertTextModeAdjustIndentation {
		t.Fatalf("insertTextMode=%v want adjustIndentation", layers.InsertTextMode)
	}
}

func findItem(t *testing.T, items []protocol.CompletionItem, label string) protocol.CompletionItem {
	t.Helper()
	for _, it := range items {
		if it.Label == label {
			return it
		}
	}
	t.Fatalf("missing %s in %v", label, itemLabels(items))
	return protocol.CompletionItem{}
}

func TestMacroNameSnippetAtMacrosIndent(t *testing.T) {
	src := []byte("" +
		"macros:\n" +
		"  person:\n" +
		"    compute: env(\"USER\")\n" +
		"\n" +
		"routines:\n" +
		"  greet:\n" +
		"    steps:\n" +
		"      - print: Hi\n")
	pos := protocol.Position{Line: 3, Character: 2}
	yc, items := completeYAML(t, src, pos)
	if yc.Kind != contextKey || yc.Indent != 2 {
		t.Fatalf("yc=%+v", yc)
	}
	var name *protocol.CompletionItem
	for i := range items {
		if items[i].Label == "name" {
			name = &items[i]
			break
		}
	}
	if name == nil || name.TextEdit == nil {
		t.Fatalf("missing name snippet, got %v", itemLabels(items))
	}
	if name.InsertTextMode != protocol.InsertTextModeAdjustIndentation {
		t.Errorf("name insertTextMode=%v want adjustIndentation", name.InsertTextMode)
	}
	wantInsert := "${1:name}:\n  $0"
	if name.TextEdit.NewText != wantInsert {
		t.Fatalf("insert=%q want %q", name.TextEdit.NewText, wantInsert)
	}

	o := &overlay{openContent: append([]byte(nil), src...)}
	o.applyContentChanges([]contentChange{{
		Range: &name.TextEdit.Range,
		Text:  "name:\n  ",
	}})
	got := string(o.openContentSnapshot())
	want := "" +
		"macros:\n" +
		"  person:\n" +
		"    compute: env(\"USER\")\n" +
		"  name:\n" +
		"  \n" +
		"routines:\n" +
		"  greet:\n" +
		"    steps:\n" +
		"      - print: Hi\n"
	if got != want {
		t.Fatalf("overlay corrupted:\n%s\nwant:\n%s", got, want)
	}
}

func TestManifestRootCompletions(t *testing.T) {
	src := []byte("\n")
	_, items := completeYAMLWith(t, rootSpecForFile("rutina-manifest.yaml"), src, protocol.Position{Line: 0, Character: 0})
	got := itemLabels(items)
	for _, want := range []string{"name", "app_dirs", "workspace", "dependencies"} {
		if _, ok := got[want]; !ok {
			t.Errorf("missing %q in %v", want, keys(got))
		}
	}
	if _, ok := got["routines"]; ok {
		t.Errorf("namespace key routines should not appear on manifest")
	}
}

func TestManifestDependencyMutex(t *testing.T) {
	src := []byte("" +
		"dependencies:\n" +
		"  foo:\n" +
		"    url: https://example.com\n" +
		"    \n")
	yc, items := completeYAMLWith(t, rootSpecForFile("rutina-manifest.yaml"), src, protocol.Position{Line: 3, Character: 4})
	if yc.Kind != contextKey {
		t.Fatalf("kind=%v path=%v", yc.Kind, yc.Path)
	}
	got := itemLabels(items)
	if _, ok := got["hash"]; !ok {
		t.Errorf("missing hash after url in %v", keys(got))
	}
	if _, ok := got["path"]; ok {
		t.Errorf("mutex path should not appear with url")
	}
}

func keys(m map[string]struct{}) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
