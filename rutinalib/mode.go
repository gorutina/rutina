// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package rutinalib

type Mode int

// const (
// 	_ Mode = 1 << iota
// )

var mode Mode

func (m Mode) IsEnabled() bool {
	return mode&m != 0
}

func (m Mode) SetEnabled(e bool) {
	if e {
		mode |= m
	} else {
		mode &^= m
	}
}
