// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package actions

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path"
	"strings"
	"text/template"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/builtin"
	"github.com/expr-lang/expr/conf"
	"github.com/gorutina/rutina/actions/filesys"
	. "github.com/gorutina/rutina/states"
	. "github.com/gorutina/rutina/values"
	"github.com/iancoleman/strcase"
)

func withExprFunctions(state *State) expr.Option {
	return func(c *conf.Config) {
		// Function log prints a value to stderr and returns it unchanged.
		//
		// The printed form is the same one used by the print action.
		expr.Function("log",
			func(params ...any) (any, error) {
				v := params[0]
				fmt.Fprintln(os.Stderr, formatPrintValue(v))
				return v, nil
			},
			new(func(any) any),
		)(c)

		// Function logJSON prints a value to stderr as indented JSON and returns
		// it unchanged.
		expr.Function("logJSON",
			func(params ...any) (any, error) {
				v := params[0]
				jsonBytes, err := json.MarshalIndent(v, "", "  ")
				if err != nil {
					return nil, err
				}
				fmt.Fprintln(os.Stderr, string(jsonBytes))
				return v, nil
			},
			new(func(any) (any, error)),
		)(c)

		// Function env returns the value of an environment variable, or an empty
		// string when it is unset.
		expr.Function("env",
			func(params ...any) (any, error) {
				return os.Getenv(params[0].(string)), nil
			},
			new(func(name string) string),
		)(c)

		// Function envFallback returns the value of an environment variable.
		//
		// When the variable is unset, the second argument is returned instead.
		// An empty but set variable is not replaced.
		expr.Function("envFallback",
			func(params ...any) (any, error) {
				v, ok := os.LookupEnv(params[0].(string))
				if !ok {
					return params[1], nil
				}
				return v, nil
			},
			new(func(name, fallback string) string),
		)(c)

		// Function macro calls a named macro and returns its result.
		//
		// Arguments after the name are passed to the macro. An unknown name is an
		// error.
		expr.Function("macro",
			func(params ...any) (any, error) {
				name := params[0].(string)
				m, ok := state.Macro(name)
				if !ok {
					return nil, fmt.Errorf("unknown macro: %q", name)
				}
				return m.Execute(state, params[1:]...)
			},
			new(func(m string, params ...any) any),
		)(c)

		// Function fields splits a string around whitespace, as [strings.Fields]
		// does in Go.
		expr.Function("fields",
			func(params ...any) (any, error) {
				return strings.Fields(params[0].(string)), nil
			},
			new(strings.Fields),
		)(c)

		// Function lines splits a string into lines.
		//
		// A trailing carriage return or line feed is removed from each line. A
		// final empty line is kept when the string ends with a line break.
		expr.Function("lines",
			func(params ...any) (any, error) {
				var lines []string
				for line := range strings.Lines(params[0].(string)) {
					lines = append(lines, strings.TrimRight(line, "\r\n"))
				}
				return lines, nil
			},
			new(func(s string) []string),
		)(c)

		// Function camel converts a string to lowerCamelCase.
		expr.Function("camel",
			func(params ...any) (any, error) {
				return strcase.ToLowerCamel(params[0].(string)), nil
			},
			new(strcase.ToLowerCamel),
		)(c)

		// Function kebab converts a string to kebab-case.
		expr.Function("kebab",
			func(params ...any) (any, error) {
				return strcase.ToKebab(params[0].(string)), nil
			},
			new(strcase.ToKebab),
		)(c)

		// Function pascal converts a string to PascalCase.
		expr.Function("pascal",
			func(params ...any) (any, error) {
				return strcase.ToCamel(params[0].(string)), nil
			},
			new(strcase.ToCamel),
		)(c)

		// Function snake converts a string to snake_case.
		expr.Function("snake",
			func(params ...any) (any, error) {
				return strcase.ToSnake(params[0].(string)), nil
			},
			new(strcase.ToSnake),
		)(c)

		// Function basename returns the last element of a path.
		expr.Function("basename",
			func(params ...any) (any, error) {
				return path.Base(params[0].(string)), nil
			},
			new(path.Base),
		)(c)

		// Function dirname returns a path without its last element.
		expr.Function("dirname",
			func(params ...any) (any, error) {
				return path.Dir(params[0].(string)), nil
			},
			new(path.Dir),
		)(c)

		// Function extname returns the file extension, including the leading dot.
		expr.Function("extname",
			func(params ...any) (any, error) {
				return path.Ext(params[0].(string)), nil
			},
			new(path.Ext),
		)(c)

		// Function matchesGlob reports whether a name matches a doublestar pattern.
		//
		// The name is the first argument and the pattern is the second. ** crosses
		// directories; an invalid pattern is an error.
		expr.Function("matchesGlob",
			func(params ...any) (any, error) {
				return doublestar.Match(params[1].(string), params[0].(string))
			},
			new(func(name string, pattern string) (bool, error)),
		)(c)

		// Function escapeGlob escapes glob metacharacters in a string.
		//
		// *, ?, \, [, ], { and } are prefixed with a backslash so the result can
		// be matched literally.
		expr.Function("escapeGlob",
			func(params ...any) (any, error) {
				s := params[0].(string)
				b := make([]byte, 2*len(s))
				var newIdx int
				for idx := range len(s) {
					switch s[idx] {
					case '*', '?', '\\', '[', ']', '{', '}':
						b[newIdx] = '\\'
						newIdx++
					}
					b[newIdx] = s[idx]
					newIdx++
				}
				return string(b[0:newIdx]), nil
			},
			new(func(string) string),
		)(c)

		// Function normalize cleans a path, as [path.Clean] does in Go.
		//
		// . and .. elements are removed and repeated separators are collapsed.
		// The result uses forward slashes.
		expr.Function("normalize",
			func(params ...any) (any, error) {
				return path.Clean(params[0].(string)), nil
			},
			new(path.Clean),
		)(c)

		// Function md5Sum returns the MD5 checksum of a string as lowercase hex.
		expr.Function("md5Sum",
			func(params ...any) (any, error) {
				hash := md5.Sum([]byte(params[0].(string)))
				return hex.EncodeToString(hash[:]), nil
			},
			new(func(s string) string),
		)(c)

		// Function sha1Sum returns the SHA-1 checksum of a string as lowercase hex.
		expr.Function("sha1Sum",
			func(params ...any) (any, error) {
				hash := sha1.Sum([]byte(params[0].(string)))
				return hex.EncodeToString(hash[:]), nil
			},
			new(func(s string) string),
		)(c)

		// Function sha256Sum returns the SHA-256 checksum of a string as lowercase hex.
		expr.Function("sha256Sum",
			func(params ...any) (any, error) {
				hash := sha256.Sum256([]byte(params[0].(string)))
				return hex.EncodeToString(hash[:]), nil
			},
			new(func(s string) string),
		)(c)

		// Function sha512Sum returns the SHA-512 checksum of a string as lowercase hex.
		expr.Function("sha512Sum",
			func(params ...any) (any, error) {
				hash := sha512.Sum512([]byte(params[0].(string)))
				return hex.EncodeToString(hash[:]), nil
			},
			new(func(s string) string),
		)(c)
	}
}

var templateFuncs = template.FuncMap{}

func withTemplateFuncs(state *State) template.FuncMap {
	c := conf.CreateNew()
	withExprFunctions(state)(c)
	m := maps.Clone(templateFuncs)
	m["compute"] = func(s string) (any, error) {
		program, err := expr.Compile(s, withExprFunctions(state))
		if err != nil {
			return nil, err
		}
		output, err := expr.Run(program, state.ToEnv())
		if err != nil {
			return nil, err
		}
		return output, nil
	}
	for _, fn := range c.Functions {
		if fn.Func != nil {
			m[fn.Name] = fn.Func
		}
	}
	return m
}

func init() {
	for _, fn := range builtin.Builtins {
		if fn.Predicate {
			continue
		}
		if fn.Fast != nil {
			templateFuncs[fn.Name] = fn.Fast
		}
		if fn.Func != nil {
			templateFuncs[fn.Name] = fn.Func
		}
		if fn.Safe != nil {
			templateFuncs[fn.Name] = func(args ...any) (any, error) {
				v, _, err := fn.Safe()
				return v, err
			}
		}
	}

	CustomizeExprUsing(withExprFunctions)
	filesys.CustomizeTemplateFuncsUsing(withTemplateFuncs)
}
