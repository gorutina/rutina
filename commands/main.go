// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package commands

import (
	"context"
	_ "embed"
	"os"
	"os/signal"
	"syscall"

	"github.com/gorutina/rutina/states"
	"github.com/pterm/pterm"
	"github.com/spf13/cobra"
)

var version = "development"

var Main cobra.Command

//go:embed usage/default.tmpl
var defaultUsageTemplate string

func init() {
	Main.Use = "rutina"
	Main.Short = "Rutina: Automate tasks and build interactive CLIs."
	Main.Version = version
	Main.SilenceErrors = true
	Main.SilenceUsage = true
	Main.Args = cobra.NoArgs
	Main.Run = failAlways
	Main.SetUsageTemplate(defaultUsageTemplate)
}

func failAlways(cmd *cobra.Command, _ []string) {
	_ = cmd.Help()
	os.Exit(1)
}

var state *states.State

func init() {
	ctx, cancel := context.WithCancelCause(context.Background())
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	state = states.NewState(ctx).WithCancel(func(cause error) {
		cancel(cause)
		stop()
	})
}

func Execute(cmd *cobra.Command) {
	err := cmd.ExecuteContext(state)
	if err != nil {
		pterm.Error.WithWriter(os.Stderr).Println(err)
		os.Exit(1)
	}
}
