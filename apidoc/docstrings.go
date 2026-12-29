// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package apidoc

import (
	"bytes"
	"fmt"
	"go/doc/comment"
	"go/token"
	"iter"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"

	"github.com/dave/dst"
	"github.com/dave/dst/decorator"
	"github.com/gorutina/rutina/actions"
	"golang.org/x/tools/go/packages"
)

type actionDef struct {
	name string
	typ  reflect.Type
}

func decorationText(decs dst.Decorations) string {
	if len(decs) == 0 {
		return ""
	}
	buf := &bytes.Buffer{}
	for _, dec := range decs {
		if len(dec) < 3 {
			fmt.Fprintln(buf)
			continue
		}
		fmt.Fprintln(buf, dec[3:])
	}
	return buf.String()
}

func exprFunctionName(expr dst.Expr) (string, bool) {
	outer, ok := expr.(*dst.CallExpr)
	if !ok {
		return "", false
	}
	call := outer
	if inner, ok := outer.Fun.(*dst.CallExpr); ok {
		call = inner
	}
	if !isExprFunction(call.Fun) || len(call.Args) == 0 {
		return "", false
	}
	lit, ok := call.Args[0].(*dst.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	name, err := strconv.Unquote(lit.Value)
	if err != nil {
		return lit.Value, true
	}
	return name, true
}

func isExprFunction(fun dst.Expr) bool {
	switch fun := fun.(type) {
	case *dst.Ident:
		return fun.Path == "github.com/expr-lang/expr" && fun.Name == "Function"
	case *dst.SelectorExpr:
		id, ok := fun.X.(*dst.Ident)
		return ok && id.Name == "expr" && fun.Sel.Name == "Function"
	default:
		return false
	}
}

type Pair struct {
	Name      string
	Docstring string
}

type Docstrings struct {
	Actions   []Pair
	Functions []Pair
}

func NewCommentConverter() func(c string) string {
	var p comment.Parser
	pr := comment.Printer{
		DocLinkBaseURL: "https://pkg.go.dev",
		HeadingLevel:   4,
		HeadingID:      func(*comment.Heading) string { return "" },
	}
	return func(c string) string {
		return string(pr.Markdown(p.Parse(c)))
	}
}

func LoadPkgs() []*decorator.Package {
	_, file, _, ok := runtime.Caller(0)
	dir := "."
	if ok {
		dir = filepath.Join(filepath.Dir(file), "..")
	}
	pkgs, err := decorator.Load(&packages.Config{Mode: packages.LoadSyntax, Dir: dir}, "github.com/gorutina/rutina/actions")
	if err != nil {
		panic(err)
	}
	return pkgs
}

func GetActionDocstrings(pkgs []*decorator.Package, convertComment func(c string) string) iter.Seq2[string, string] {
	names := map[string]actionDef{}
	for name, factory := range actions.All {
		typ := reflect.ValueOf(factory()).Elem().Type()
		typeName := typ.Name()
		if idx := strings.IndexRune(typeName, '['); idx >= 0 {
			typeName = typeName[:idx]
		}
		names[typeName] = actionDef{
			name: name,
			typ:  typ,
		}
	}
	return func(yield func(string, string) bool) {
		for _, pkg := range pkgs {
			for _, file := range pkg.Syntax {
				for _, decl := range file.Decls {
					genDecl, ok := decl.(*dst.GenDecl)
					if !ok || genDecl.Tok != token.TYPE {
						continue
					}
					for _, spec := range genDecl.Specs {
						typeSpec, ok := spec.(*dst.TypeSpec)
						if !ok {
							return
						}
						actionDef, ok := names[typeSpec.Name.Name]
						if !ok {
							continue
						}
						doc := decorationText(typeSpec.Decs.Start)
						if doc == "" {
							doc = decorationText(genDecl.Decs.Start)
						}
						doc = convertComment(doc)
						inst := reflect.Zero(actionDef.typ).Interface()
						instWithExamples, ok := inst.(interface{ MetaExamples() []string })
						if ok {
							for _, example := range instWithExamples.MetaExamples() {
								doc += "\n```yaml\n" + strings.TrimSpace(example) + "\n```\n"
							}
						}
						if !yield(actionDef.name, doc) {
							return
						}
					}
				}
			}
		}
	}
}

func GetFunctionDocstrings(pkgs []*decorator.Package, convertComment func(c string) string) iter.Seq2[string, string] {
	return func(yield func(string, string) bool) {
		for _, pkg := range pkgs {
			for _, file := range pkg.Syntax {
				dst.Inspect(file, func(node dst.Node) bool {
					stmt, ok := node.(*dst.ExprStmt)
					if !ok {
						return true
					}
					name, ok := exprFunctionName(stmt.X)
					if !ok {
						return true
					}
					return yield(name, convertComment(decorationText(stmt.Decs.Start)))
				})
			}
		}
	}
}
