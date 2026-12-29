// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package actions

// Construct defer pushes a new entry onto the defer stack. All defer entries
// are executed in Last In First Out order, immediately before the routine ends.
// This is useful for ensuring that certain stuff is always done, even when the
// routine has returned early.
type actionDefer struct{ actionBuiltin }

func (actionDefer) MetaExamples() []string {
	return []string{`
- defer:
    - print: "This will print second."
- defer:
    - print: "This will print first."

- if: "1 + 1 != 2"
  steps:
    - print: "Arithmetic error"
    - return:
      # We reached the end, but this will always be printed:
      # This will print first.
      # This will print second.

- print: "Arithemtic still works!"
# We reached the end, but this will always be printed:
# This will print first.
# This will print second.
`}
}

func init() {
	registerBuiltin("defer", func() Action {
		return &actionDefer{}
	})
}
