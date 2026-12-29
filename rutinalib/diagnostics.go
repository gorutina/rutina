// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package rutinalib

import (
	"fmt"
	"io"

	"github.com/goccy/go-yaml/printer"
	"github.com/goccy/go-yaml/token"
	"github.com/gookit/color"
	"github.com/gorutina/rutina/rayo/tokens"
	"github.com/pterm/pterm"
)

type DiagnosticType int

const (
	DiagnosticTypeParseYAML DiagnosticType = iota + 1
	DiagnosticTypeRayo
	DiagnosticTypeRutina
)

type DiagnosticLevel int

const (
	DiagnosticLevelError DiagnosticLevel = iota + 1
)

type Diagnostic struct {
	File       string
	Type       DiagnosticType
	Level      DiagnosticLevel
	Range      tokens.Range
	Token      *token.Token
	Message    string
	MessageRaw string
}

type Error Diagnostic

func (e *Error) Error() string {
	return e.Message
}

type DiagnosticHandler interface {
	Accept(diagnostic *Diagnostic)
	Invalidate(path string)
}

type diagnosticDiscarder struct{}

func (*diagnosticDiscarder) Accept(*Diagnostic) {}

func (*diagnosticDiscarder) Invalidate(string) {}

var DiagnosticDiscarder DiagnosticHandler = &diagnosticDiscarder{}

type diagnosticPrinter struct {
	writer      io.Writer
	yamlPrinter printer.Printer
	lastFile    string
}

func (p *diagnosticPrinter) Accept(d *Diagnostic) {
	switch d.Type {
	case DiagnosticTypeParseYAML:
		fmt.Fprint(p.writer, d.Message+"\n\n")
	case DiagnosticTypeRayo:
		if p.lastFile != d.File {
			if p.lastFile != "" {
				fmt.Fprintln(p.writer)
			}
			fmt.Fprintf(p.writer, "Rayo errors occurred in %s:\n\n", d.File)
		}
		fallthrough
	case DiagnosticTypeRutina:
		// fmt.Fprintf(p.writer, "\n  %d:%d - %d:%d  %s\n", r.Start.Line, r.Start.Column, r.End.Line, r.End.Column, msg)
		fmt.Fprintf(p.writer, "  %d:%d  %s\n", d.Range.Start.Line, d.Range.Start.Column, pterm.Red(d.Message))
		if p.lastFile == "" && d.Token != nil {
			fmt.Fprintln(p.writer, p.yamlPrinter.PrintErrorToken(d.Token, color.Enable)+"\n")
		}
		p.lastFile = d.File
	}
}

func (p *diagnosticPrinter) Invalidate(string) {}

func NewDiagnosticPrinter(w io.Writer) DiagnosticHandler {
	return &diagnosticPrinter{writer: w}
}
