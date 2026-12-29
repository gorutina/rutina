// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package methods

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/gorutina/rutina/apidoc"
	"github.com/gorutina/rutina/apidoc/data"
	"github.com/gorutina/rutina/rutinalib"
	"github.com/segmentio/encoding/json"
	"go.lsp.dev/jsonrpc2"
	"go.lsp.dev/protocol"
)

func (s *Session) Hover(ctx context.Context, reply jsonrpc2.Replier, req jsonrpc2.Request) error {
	var params protocol.HoverParams
	if err := json.Unmarshal(req.Params(), &params); err != nil {
		return reply(ctx, nil, fmt.Errorf("%s: %w", jsonrpc2.ErrParse, err))
	}

	dir, name, _, ok := s.uriToLocal(params.TextDocument.URI)
	if !ok || !rutinalib.IsRutinaFile(name) {
		return reply(ctx, nil, nil)
	}
	index := s.loadDir(dir)
	if index == nil || index.paths[name] == nil {
		return reply(ctx, nil, nil)
	}
	src := index.paths[name].openContentSnapshot()
	line := lineAt(src, params.Position.Line)
	current := parseYAMLLine(line)
	if current.key == "" || params.Position.Character < uint32(current.keyCol) || params.Position.Character > uint32(current.colonCol) {
		return reply(ctx, nil, nil)
	}

	yc := resolveYAMLContext(src, params.Position)
	rule := documentationRule(apidoc.Doc, yc.Path, current.key, yc.SiblingKeys, yc.SiblingValues)
	doc := ""
	if rule != nil {
		doc = rule.Doc
	}
	if doc == "" {
		doc = actionDocumentation(current.key)
	}
	if doc == "" {
		return reply(ctx, nil, nil)
	}
	return reply(ctx, &protocol.Hover{Contents: protocol.MarkupContent{
		Kind:  protocol.Markdown,
		Value: doc,
	}}, nil)
}

var actionDocstrings = sync.OnceValue(func() map[string]string {
	docs := map[string]string{}
	for name, doc := range apidoc.GetActionDocstrings(apidoc.LoadPkgs(), apidoc.NewCommentConverter()) {
		docs[name] = strings.TrimSpace(doc)
	}
	return docs
})

func actionDocumentation(key string) string {
	return actionDocstrings()[key]
}

func lineAt(src []byte, line uint32) string {
	lines := splitLines(string(src))
	if int(line) >= len(lines) {
		return ""
	}
	return lines[line]
}

func prefixNewline(value string) string {
	if value == "" {
		return ""
	}
	return "\n\n" + value
}

func documentationRule(documentation *data.Documentation, path []pathSeg, key string, _ []string, _ map[string]string) *data.Definition {
	target := documentationTarget(path, key)
	var found *data.Definition
	best := -1
	seen := map[string]struct{}{}
	var walk func(pattern, scope string, definition *data.Definition)
	walk = func(pattern, scope string, definition *data.Definition) {
		mark := pattern + "\x00" + scope
		if _, ok := seen[mark]; ok {
			return
		}
		seen[mark] = struct{}{}
		parts := splitDocumentationPath(pattern)
		if len(parts) > len(target) || !matchDocumentationParts(parts, target[:len(parts)]) {
			return
		}
		if definition != nil && len(parts) == len(target) && definition.Doc != "" && documentationSpecificity(parts) >= best {
			found = definition
			best = documentationSpecificity(parts)
		}
		if scope != "" && len(parts) < len(target) {
			prefix := scope + "."
			for name, child := range documentation.Definitions {
				if strings.HasPrefix(name, prefix) {
					walk(pattern+"."+name[len(prefix):], name, child)
				}
			}
		}
		if definition == nil {
			return
		}
		for _, use := range definition.Use {
			walk(pattern, use, documentation.Definitions[use])
		}
	}
	for pattern, definition := range documentation.Document {
		walk(pattern, "", definition)
	}
	return found
}

func documentationSpecificity(parts []string) int {
	score := 0
	for _, part := range parts {
		if part != "*" && part != "[*]" {
			score++
		}
	}
	return score
}

func documentationTarget(path []pathSeg, key string) []string {
	target := make([]string, 0, len(path)+2)
	target = append(target, "$")
	for _, seg := range path {
		if seg.Index != nil {
			target = append(target, "[*]")
			continue
		}
		target = append(target, seg.Key)
	}
	if key != "" {
		target = append(target, key)
	}
	return target
}

func splitDocumentationPath(pattern string) []string {
	parts := make([]string, 0)
	var current strings.Builder
	for i := 0; i < len(pattern); i++ {
		if pattern[i] == '\\' && i+1 < len(pattern) {
			current.WriteByte(pattern[i+1])
			i++
			continue
		}
		if pattern[i] == '.' {
			parts = appendDocumentationPart(parts, current.String())
			current.Reset()
			continue
		}
		current.WriteByte(pattern[i])
	}
	return appendDocumentationPart(parts, current.String())
}

func appendDocumentationPart(parts []string, part string) []string {
	if before, ok := strings.CutSuffix(part, "[*]"); ok {
		if before != "" {
			parts = append(parts, before)
		}
		return append(parts, "[*]")
	}
	return append(parts, part)
}

func matchDocumentationParts(parts, target []string) bool {
	if len(parts) != len(target) {
		return false
	}
	for i, part := range parts {
		switch part {
		case "*":
			if target[i] == "[*]" {
				return false
			}
		case "[*]":
			if target[i] != "[*]" {
				return false
			}
		default:
			if part != target[i] {
				return false
			}
		}
	}
	return true
}
