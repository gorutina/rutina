// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package methods

import (
	"strings"
	"testing"

	"github.com/gorutina/rutina/apidoc"
	"github.com/gorutina/rutina/apidoc/data"
)

func TestDocumentationRule(t *testing.T) {
	rule := documentationRule(apidoc.Doc, nil, "macros", nil, nil)
	if rule == nil {
		t.Fatal("documentation rule not found")
	}
	if !strings.HasPrefix(rule.Doc, "Macros are pure functions") {
		t.Errorf("doc = %q", rule.Doc)
	}
}

func TestDocumentationRuleForInlinedAction(t *testing.T) {
	path := []pathSeg{{Key: "routines"}, {Key: "init"}}
	rule := documentationRule(apidoc.Doc, path, "for", nil, nil)
	if rule == nil {
		t.Fatal("documentation rule not found")
	}
	if !strings.HasPrefix(rule.Doc, "Runs this action for every item specified.") {
		t.Errorf("doc = %q", rule.Doc)
	}
}

func TestDocumentationRuleForStepAction(t *testing.T) {
	path := []pathSeg{{Key: "routines"}, {Key: "inject"}}
	rule := documentationRule(apidoc.Doc, path, "if", nil, nil)
	if rule == nil {
		t.Fatal("documentation rule not found")
	}
	if rule.Doc != "Condition that must be fulfilled for the action to run." {
		t.Errorf("doc = %q", rule.Doc)
	}
}

func TestDocumentationRuleForNestedStepAction(t *testing.T) {
	index := 0
	path := []pathSeg{{Key: "routines"}, {Key: "inject"}, {Key: "else"}, {Index: &index}}
	rule := documentationRule(apidoc.Doc, path, "var", nil, nil)
	if rule == nil {
		t.Fatal("documentation rule not found")
	}
	if !strings.HasPrefix(rule.Doc, "Name of a local variable") {
		t.Errorf("doc = %q", rule.Doc)
	}
}

func TestDocumentationRuleAppliesUse(t *testing.T) {
	documentation := &data.Documentation{
		Document: map[string]*data.Definition{
			"$.item.*": {Use: []string{"opt"}},
		},
		Definitions: map[string]*data.Definition{
			"opt":          {Use: []string{"extra"}},
			"opt.flag":     {Doc: "general"},
			"extra":        {},
			"extra.flag":   {Doc: "dependent"},
			"opt.child[*]": {Use: []string{"inner"}},
			"inner.value":  {Doc: "nested"},
		},
	}

	if rule := documentationRule(documentation, []pathSeg{{Key: "item"}, {Key: "one"}}, "flag", nil, nil); rule == nil || rule.Doc != "dependent" {
		t.Errorf("use rule = %#v", rule)
	}
	index := 0
	if rule := documentationRule(documentation, []pathSeg{{Key: "item"}, {Key: "one"}, {Key: "child"}, {Index: &index}}, "value", nil, nil); rule == nil || rule.Doc != "nested" {
		t.Errorf("nested rule = %#v", rule)
	}
}

func TestActionDocumentation(t *testing.T) {
	doc := actionDocumentation("sleep")
	if !strings.Contains(doc, "Atom sleep blocks") {
		t.Fatalf("sleep doc = %q", doc)
	}
	if actionDocumentation("not_an_action") != "" {
		t.Fatal("unexpected documentation")
	}
}
