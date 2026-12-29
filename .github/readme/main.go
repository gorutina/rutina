// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strings"
	"text/template"
	"unicode"

	"github.com/gorutina/rutina/apidoc"
	"github.com/gorutina/rutina/commands"
	"github.com/spf13/cobra"
)

var tmpl = template.New("template.md").Funcs(template.FuncMap{
	"repeat": strings.Repeat,
	"commandData": func(level int, use string, cmd *cobra.Command) *commandData {
		cmd.AddCommand()
		name := strings.Fields(cmd.Use)[0]
		if use == "" {
			use = name
		} else {
			use += " " + name
		}
		return &commandData{
			Level: level + 1,
			Use:   use,
			Cmd:   cmd,
		}
	},
})

type templateData struct {
	RootCommand      *cobra.Command
	ActionDocPairs   []docPair
	FunctionDocPairs []docPair
}

type commandData struct {
	Level int
	Use   string
	Cmd   *cobra.Command
}

type docPair struct {
	Name string
	Doc  string
}

func generate() error {
	tmpl, err := tmpl.ParseFiles("template.md")
	if err != nil {
		return err
	}
	buf := &bytes.Buffer{}
	actionDocPairs := []docPair{}
	functionDocPairs := []docPair{}
	pkgs := apidoc.LoadPkgs()
	convertComment := apidoc.NewCommentConverter()
	for name, doc := range apidoc.GetActionDocstrings(pkgs, convertComment) {
		pair := docPair{Name: name, Doc: doc}
		if pair.Doc == "" {
			pair.Doc = fmt.Sprintf("Atom %s is to be documented.\n", pair.Name)
		}
		actionDocPairs = append(actionDocPairs, pair)
	}
	for name, doc := range apidoc.GetFunctionDocstrings(pkgs, convertComment) {
		pair := docPair{Name: name, Doc: doc}
		if pair.Doc == "" {
			pair.Doc = fmt.Sprintf("Function %s is to be documented.\n", pair.Name)
		}
		functionDocPairs = append(functionDocPairs, pair)
	}
	err = tmpl.Execute(buf, &templateData{
		RootCommand:      &commands.Main,
		ActionDocPairs:   actionDocPairs,
		FunctionDocPairs: functionDocPairs,
	})
	if err != nil {
		return err
	}
	doc, toc := &bytes.Buffer{}, &bytes.Buffer{}
	var depth int
	enabled := true
	segs := []string{}
	for scanner := bufio.NewScanner(bytes.NewReader(buf.Bytes())); scanner.Scan(); {
		text := scanner.Text()
		if strings.HasPrefix(text, "```") {
			enabled = !enabled
		}
		if !enabled || !strings.HasPrefix(text, "#") {
			fmt.Fprintln(doc, text)
			continue
		}
		hashes := strings.IndexFunc(text, func(r rune) bool {
			return r != '#'
		})
		title := strings.TrimSpace(text[hashes:])
		currentDepth := max(hashes, 2) - 1
		if currentDepth > depth {
			segs = append(segs, title)
		} else {
			if currentDepth < depth {
				segs = segs[:len(segs)+currentDepth-depth]
			}
			segs[len(segs)-1] = title
		}
		depth = currentDepth
		anchorName := strings.Map(func(r rune) rune {
			if r == '-' || r == '_' || unicode.IsSpace(r) {
				return '-'
			}
			if r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' {
				return unicode.ToLower(r)
			}
			return -1
		}, strings.Join(segs, "--"))
		if toc.Len() > 0 {
			fmt.Fprintln(toc)
		}
		fmt.Fprintf(toc, "%s- [%s](#%s)", strings.Repeat(" ", (depth-1)*2), title, anchorName)
		fmt.Fprintf(doc, "<a id=%q></a>\n%s\n", anchorName, text)
	}
	content := strings.ReplaceAll(doc.String(), "<!-- TABLE OF CONTENTS -->", toc.String())
	return os.WriteFile("../../readme.md", []byte(content), 0o666)
}

func main() {
	err := generate()
	if err != nil {
		panic(err)
	}
}
