// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package commands

import (
	"fmt"
	"os"
	"time"

	"github.com/gorutina/rutina/langserver"
	"github.com/spf13/cobra"
)

var LSP cobra.Command

func init() {
	LSP.Use = "lsp"
	LSP.Short = "Start the language server"
	LSP.Long = `Serves the Rutina language server on stdin and stdout.

Editors use it for diagnostics, hover, and completion. The process keeps running until the client closes the connection.`
	LSP.ValidArgsFunction = cobra.NoFileCompletions
	LSP.Args = cobra.NoArgs
	LSP.RunE = runLSPCmd

	Main.AddCommand(&LSP)
}

func runLSPCmd(cmd *cobra.Command, _ []string) error {
	time.AfterFunc(100*time.Millisecond, func() {
		fmt.Fprintln(os.Stderr, "Rutina Language Server")
		fmt.Fprintf(os.Stderr, "rutina version %s\n", version)
	})
	return langserver.RunStdio(cmd.Context(), version)
}
