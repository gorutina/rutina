// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package commands

import (
	"fmt"

	mcobra "github.com/muesli/mango-cobra"
	"github.com/muesli/roff"
	"github.com/spf13/cobra"
)

var Man cobra.Command

func init() {
	Man.Use = "man"
	Man.Short = "Print the man page"
	Man.Long = `Writes a groff man page for rutina and its subcommands to stdout.

The page is section 1 and includes the descriptions and flags known at startup.`
	Man.ValidArgsFunction = cobra.NoFileCompletions
	Man.Args = cobra.NoArgs
	Man.RunE = runManCmd

	Main.AddCommand(&Man)
}

func runManCmd(cmd *cobra.Command, args []string) error {
	manPage, err := mcobra.NewManPage(1, &Main)
	if err != nil {
		return err
	}
	fmt.Print(manPage.Build(roff.NewDocument()))
	return nil
}
