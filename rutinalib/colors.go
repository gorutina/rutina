// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package rutinalib

import (
	"fmt"
	"os"

	"github.com/gookit/color"
	"github.com/pterm/pterm"
)

var (
	DefaultColor = pterm.ThemeDefault.DefaultText[0]
	SuccessColor = pterm.ThemeDefault.SuccessMessageStyle[0]
	WarningColor = pterm.ThemeDefault.WarningMessageStyle[0]
	ErrorColor   = pterm.ThemeDefault.ErrorMessageStyle[0]
)

func init() {
	color.NotRenderTag()
}

func Println(a ...any) {
	DefaultColor.Println(a...)
}

func Printf(format string, a ...any) {
	DefaultColor.Printf(format, a...)
}

func EprintlnColor(c pterm.Color, a ...any) {
	fmt.Fprintln(os.Stderr, c.Sprint(a...))
}

func EprintfColor(c pterm.Color, format string, a ...any) {
	fmt.Fprintln(os.Stderr, c.Sprintf(format, a...))
}
