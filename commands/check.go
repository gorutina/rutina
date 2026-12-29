// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package commands

import (
	"errors"
	"fmt"
	"os"

	"github.com/gorutina/rutina/rutinalib"
	"github.com/spf13/cobra"
)

var Check cobra.Command

func init() {
	Check.Use = "check"
	Check.Short = "Check the current configuration"
	Check.Long = `Loads the Rutina files in the current directory and reports the first error.

YAML problems are printed with their diagnostics. A clean configuration exits without output.`
	Check.ValidArgsFunction = cobra.NoFileCompletions
	Check.Args = cobra.NoArgs
	Check.RunE = runCheckCmd

	Main.AddCommand(&Check)
}

func runCheckCmd(*cobra.Command, []string) error {
	return ensureStartupOK()
}

func ensureStartupOK() error {
	if _, ok := errors.AsType[rutinalib.YAMLError](startupErr); ok {
		diagnosticBuf.WriteTo(os.Stderr)
		fmt.Fprintln(os.Stderr)
	}
	return startupErr
}
