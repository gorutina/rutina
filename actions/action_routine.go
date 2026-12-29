// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package actions

// Atom routines.<name> calls another routine by <name> and receives its return
// value upon completion.
type actionRoutine struct{ actionBuiltin }

func (actionRoutine) MetaExamples() []string {
	return []string{`
routines:
  pay:
    flags:
      currency: string
      amount: int
    steps:
      # ...
      - return: "Thank you, got ${{ flags.amount }} ${{ flags.currency }}."

  pay-10-euros:
    steps:
      - var: Message
        routines.pay:
          currency: EUR
          amount: 10
      - print: "${{ vars.Message }}"

  pay-1000-rupees:
    steps:
      - var: Message
        routines.pay:
          currency: INR
          amount: 1000
      - print: "${{ vars.Message }}"
`}
}

func init() {
	registerBuiltin("routines.\\<name\\>", func() Action {
		return &actionRoutine{}
	})
}
