// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package colorconv

import (
	"strings"

	"github.com/gookit/color"
)

var colors = map[string]color.Color{
	"black":   color.Black,
	"red":     color.Red,
	"green":   color.Green,
	"yellow":  color.Yellow,
	"blue":    color.Blue,
	"magenta": color.Magenta,
	"cyan":    color.Cyan,
	"white":   color.White,

	"gray":          color.Gray,
	"light_red":     color.LightRed,
	"light_green":   color.LightGreen,
	"light_yellow":  color.LightYellow,
	"light_blue":    color.LightBlue,
	"light_magenta": color.LightMagenta,
	"light_cyan":    color.LightCyan,
	"light_white":   color.LightWhite,
}

func FromString(s string, preferBasic, bg bool) any {
	if preferBasic {
		before, found := strings.CutSuffix(s, "_rgb")
		if c, isBasicColor := colors[before]; isBasicColor {
			if !found {
				return c
			}
			s = before
		}
	}
	c := color.HEX(s, bg)
	if c.IsEmpty() {
		c = color.RGBFromString(s, bg)
	}
	if c.IsEmpty() {
		return nil
	}
	return c
}
