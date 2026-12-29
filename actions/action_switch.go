// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package actions

// Construct switch performs exactly one of the actions, but adds the "case"
// property to all choices. If the current "case" condition is not met, Rutina
// selects the next action. If none of the conditions are met, "default" is
// selected.
type actionSwitch struct{ actionBuiltin }

func (actionSwitch) MetaExamples() []string {
	return []string{`
- var: UserChoice
  prompt:
    type: select
    message: "What country or group of countries do you want to visit next?"
    options:
      - "France"
      - "Mexico"
      - "Germany"
      - "The Anglosphere"

- switch:
    choices:
      - case: "vars.UserChoice == 'France'"
        print: "Bien-sûr !"

      - case: "vars.UserChoice == 'Mexico'"
        print: "¡Por supuesto!"

      - case: "vars.UserChoice == 'Germany'"
        print: "Natürlich!"

    default:
      - print: "Of course!"	
`}
}

func init() {
	registerBuiltin("switch", func() Action {
		return &actionSwitch{}
	})
}
