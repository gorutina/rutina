// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package commands

import (
	"fmt"
	"maps"
	"slices"

	"github.com/spf13/cobra"
)

var List cobra.Command

func init() {
	List.Use = "list"
	List.Aliases = []string{"ls"}
	List.Short = "List routines in the current directory"
	List.Long = `Prints routine names from the current directory, one per line, in sorted order.

Startup and YAML errors are reported the same way as with check.`
	List.ValidArgsFunction = cobra.NoFileCompletions
	List.Args = cobra.NoArgs
	List.RunE = runListCmd

	Main.AddCommand(&List)
}

func runListCmd(*cobra.Command, []string) error {
	err := ensureStartupOK()
	if err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(app.Root.Routines)) {
		fmt.Println(name)
	}
	return nil
}
