// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package main

import (
	"fmt"
	"os"
	"runtime/debug"

	"github.com/gorutina/rutina/commands"
)

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintln(os.Stderr, r)
			fmt.Fprint(os.Stderr, "Sorry, Rutina didn't handle this error properly.\n\n")
			debug.PrintStack()
			os.Exit(1)
		}
	}()
	commands.Execute(&commands.Main)
}
