// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package actions

// Construct steps performs several actions in sequence and passes the result of
// the previous action to the next action via the "it" variable.
type actionSteps struct{ actionBuiltin }

func (actionSteps) MetaExamples() []string {
	return []string{`
- steps:
    - print: "Hello!"
    # Assuming there is a file answer.txt with text "42":
    - read_file: "answer.txt"
    - print: "Content: ${{ it }}" # Prints: Content: 42
    - print: "Done."	 
`}
}

func init() {
	registerBuiltin("steps", func() Action {
		return &actionSteps{}
	})
}
