// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package commands

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"

	"github.com/goccy/go-json"
	"github.com/gorutina/rutina/rutinalib"
	"github.com/iancoleman/strcase"
	"github.com/pterm/pterm"
	"github.com/spf13/cobra"
)

var Run cobra.Command

//go:embed usage/run.tmpl
var runUsageTemplate string

var (
	diagnosticBuf bytes.Buffer
	startupErr    error
	app           *rutinalib.Application
)

var p = rutinalib.NewFileProcessor(rutinalib.RealFS, rutinalib.NewDiagnosticPrinter(&diagnosticBuf))

func init() {
	Run.Use = "run [routine]"
	Run.Aliases = []string{"r"}
	Run.Short = "Run a routine"
	Run.Long = `Runs a routine from the current directory.

Pass the routine name to run it directly and supply its flags. Without a name, an interactive list asks which routine to run. That list does not pass flags.`
	Run.ValidArgsFunction = cobra.NoFileCompletions
	Run.SetUsageTemplate(runUsageTemplate)
	Run.PersistentPreRunE = func(*cobra.Command, []string) error {
		return ensureStartupOK()
	}
	Run.RunE = runRunCmd

	Main.AddCommand(&Run)

	wd, err := os.Getwd()
	if err != nil {
		startupErr = err
		return
	}
	dir, files, err := p.LoadRutinaDir(wd)
	if err != nil {
		startupErr = err
		return
	}
	app, err = p.LoadApp(state, dir, files, os.Environ())
	if err != nil {
		startupErr = err
		return
	}
	for _, name := range slices.Sorted(maps.Keys(app.Root.Commands)) {
		routine := app.Root.Routines[name]
		if routine == nil {
			continue
		}
		flagGetters := map[string]func() any{}
		cmd := &cobra.Command{
			Use:     name,
			Hidden:  true,
			Long:    routine.Description,
			Aliases: routine.Aliases,
			RunE: func(*cobra.Command, []string) error {
				if app == nil {
					return errors.New("app not initialized")
				}
				flagValues := map[string]any{}
				for name, t := range flagGetters {
					flagValues[name] = t()
				}
				return app.Run(name, flagValues)
			},
		}
		cmd.SetUsageTemplate(defaultUsageTemplate)
		flags := cmd.Flags()
		for flagName, flag := range routine.Flags {
			cliName := flag.CLIName
			if cliName == "" {
				cliName = strcase.ToKebab(flagName)
			}
			switch flag.Variable.Type {
			case rutinalib.VariableTypeRaw:
				registerFlagGetter(flagGetters, flagName,
					rutinalib.DefineFlag(flags.StringP, cliName, flag),
				)
			case rutinalib.VariableTypeJSON:
				v := &jsonFlagValue{target: flag.Variable.Default}
				flags.VarP(v, flagName, flag.Shorthand, flag.Usage)
				registerFlagGetter(flagGetters, flagName,
					rutinalib.DefineFlag(v.flagFunc, flagName, flag),
				)
			case rutinalib.VariableTypeBool:
				registerFlagGetter(flagGetters, flagName,
					rutinalib.DefineFlag(flags.BoolP, cliName, flag),
				)
			case rutinalib.VariableTypeCount:
				registerFlagGetter(flagGetters, flagName,
					flags.CountP(cliName, flag.Shorthand, flag.Usage),
				)
			case rutinalib.VariableTypeFloat:
				registerFlagGetter(flagGetters, flagName,
					rutinalib.DefineFlag(flags.Float64P, cliName, flag),
				)
			case rutinalib.VariableTypeFloatList:
				registerFlagGetter(flagGetters, flagName,
					rutinalib.DefineFlag(flags.Float64SliceP, cliName, flag),
				)
			case rutinalib.VariableTypeInt:
				registerFlagGetter(flagGetters, flagName,
					rutinalib.DefineFlag(flags.IntP, cliName, flag),
				)
			case rutinalib.VariableTypeIntList:
				registerFlagGetter(flagGetters, flagName,
					rutinalib.DefineFlag(flags.IntSliceP, cliName, flag),
				)
			case rutinalib.VariableTypeIntDict:
				registerFlagGetter(flagGetters, flagName,
					rutinalib.DefineFlag(flags.StringToIntP, cliName, flag),
				)
			case rutinalib.VariableTypeString:
				registerFlagGetter(flagGetters, flagName,
					rutinalib.DefineFlag(flags.StringP, cliName, flag),
				)
			case rutinalib.VariableTypeStringList:
				registerFlagGetter(flagGetters, flagName,
					rutinalib.DefineFlag(flags.StringSliceP, cliName, flag),
				)
			case rutinalib.VariableTypeStringDict:
				registerFlagGetter(flagGetters, flagName,
					rutinalib.DefineFlag(flags.StringToStringP, cliName, flag),
				)
			default:
				panic("impossible")
			}
			if flag.Variable.Default == nil && (flag.Variable.Type != rutinalib.VariableTypeJSON || !flag.Variable.ImplicitNull) {
				cobra.MarkFlagRequired(flags, cliName)
			}
		}
		Run.AddCommand(cmd)
	}
}

func runRunCmd(cmd *cobra.Command, _ []string) error {
	ctx, cancel := context.WithCancelCause(cmd.Context())
	names := slices.Sorted(maps.Keys(app.Root.Commands))
	name, err := pterm.DefaultInteractiveSelect.
		WithOptions(names).
		WithOnInterruptFunc(func() {
			cancel(errors.New("interrupt signal received"))
		}).
		Show("Select a routine to run")
	if err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return context.Cause(ctx)
	default:
		if app == nil {
			return errors.New("app not initialized")
		}
		return app.Run(name, map[string]any{})
	}
}

type jsonFlagValue struct {
	target any
}

func (v *jsonFlagValue) flagFunc(string, string, any, string) *any {
	return &v.target
}

func (v *jsonFlagValue) Set(s string) error {
	return json.Unmarshal([]byte(s), &v.target)
}

func (v *jsonFlagValue) Type() string { return "json" }

func (v *jsonFlagValue) String() string {
	return fmt.Sprint(v.target)
}

func registerFlagGetter[T any](getters map[string]func() any, name string, ptr *T) {
	getters[name] = func() any { return *ptr }
}
