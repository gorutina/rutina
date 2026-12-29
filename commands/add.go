// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package commands

import (
	"bytes"
	"errors"
	"fmt"
	"os"

	"github.com/gorutina/rutina/rutinalib"
	"github.com/spf13/cobra"
)

var Add cobra.Command

func init() {
	Add.Use = "add [name]"
	Add.Short = "Create a new Rutina file"
	Add.Long = `Writes a new YAML file in the current directory.

Without a name, the file is rutina.yaml. A name is written as rutina.<name>.yaml.
The file can set a layer and includes a commented routine example. An existing file is left untouched.`
	Add.ValidArgsFunction = cobra.NoFileCompletions
	Add.Args = func(cmd *cobra.Command, args []string) error {
		if stdout, _ := cmd.Flags().GetBool("stdout"); stdout && len(args) != 0 {
			return errors.New("accepts zero args when --stdout/-c is set")
		}
		return cobra.MaximumNArgs(1)(cmd, args)
	}
	Add.RunE = runAddCmd
	Add.Flags().BoolP("bare", "b", false, "omit the commented routine example")
	Add.Flags().BoolP("stdout", "c", false, "print the file instead of writing it")
	Add.Flags().StringP("layer", "l", "", "set the layer field in the new file")

	Main.AddCommand(&Add)
}

func runAddCmd(cmd *cobra.Command, args []string) error {
	flags := cmd.Flags()
	stdout, _ := flags.GetBool("stdout")
	var filename string
	if !stdout {
		filename = rutinalib.KnownFilename
		if len(args) != 0 {
			filename = rutinalib.KnownFilePrefix + args[0] + rutinalib.YAMLExtension
		}
		_, err := os.Stat(filename)
		if err == nil {
			return fmt.Errorf("file %s already exists", filename)
		}
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	buf := new(bytes.Buffer)
	bare, _ := flags.GetBool("bare")
	if flags.Lookup("layer").Changed {
		layer, _ := flags.GetString("layer")
		fmt.Fprintf(buf, `layer: %s
`, layer)
		if !bare {
			fmt.Fprintln(buf)
		}
	}
	if !bare {
		fmt.Fprint(buf, `routines:
#  greet:
#    steps:
#      - print: Hi from Rutina.
`)
	}
	if stdout {
		fmt.Print(buf.String())
		return nil
	}
	return os.WriteFile(filename, buf.Bytes(), 0o644)
}
