// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package actions

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"unicode"

	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
	. "github.com/gorutina/rutina/values"
	. "github.com/gorutina/rutina/yamldata"
	"mvdan.cc/sh/v3/expand"
	"mvdan.cc/sh/v3/interp"
	"mvdan.cc/sh/v3/syntax"
)

// Atom script runs the code as a shell script in a separate, Bash-like
// interpreter. The result variable can be written to by piping to
// "$RUTINA_OUTPUT".
//
// It is recommended to run only programs that all users are likely to have
// installed. Furthermore, it is not recommended to use a CLI program whose use
// case is already covered by a Rutina atom.
type actionScript struct {
	Code         *StringExpression     `yaml:"code"`
	Args         *SliceDynamic[string] `yaml:"args,optional"`
	Silent       *Condition            `yaml:"silent,optional"`
	AllowFailure *Condition            `yaml:"allow_failure,optional"`
	FailureCodes *SliceDynamic[int]    `yaml:"failure_codes,optional"`
}

func (actionScript) MetaExamples() []string {
	return []string{fmt.Sprintf(`
- script:
    code: |-
      #!/usr/bin/sh
      git -P diff changed-file.txt > $RUTINA_OUTPUT
- sync:
    dest: "entry::diff.md"
    content: |-
      # Changes
      %[1]sdiff
      ${{ it }}
      %[1]s
`, "```")}
}

func (s *actionScript) UnmarshalYAML(ctx context.Context, unmarshal func(any) error) error {
	type A actionScript
	return UnmarshalFlat[StringExpression](ctx, unmarshal, "script", "code", (*A)(s))
}

func (s actionScript) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.HasProp("script", MappingWithFreeForm(&s.Code, state,
		rayo.ReflectsFieldsOn(s, state),
	))
}

func (s *actionScript) checkExitCode(runErr error, exitCode int, state *State) error {
	if runErr == nil {
		return nil
	}
	if s.FailureCodes != nil {
		exitCodes, err := Eval(s.FailureCodes, state)
		if err != nil {
			return err
		}
		if slices.Contains(exitCodes, exitCode) {
			return nil
		}
		return fmt.Errorf("script: %w", runErr)
	}
	allowFailure, _ := EvalOrZero(s.AllowFailure, state.With("exitCode", exitCode))
	if !allowFailure {
		return fmt.Errorf("script: %w", runErr)
	}
	return nil
}

func (s *actionScript) run(state *State) (string, error) {
	script, _ := Eval(s.Code, state)
	args := []string{"-e", "--"}
	if s.Args != nil {
		a, err := Eval(s.Args, state)
		if err != nil {
			return "", err
		}
		args = append(args, a...)
	}
	silent, err := EvalOrZero(s.Silent, state)
	if err != nil {
		return "", err
	}
	var stdout, stderr io.Writer
	if !silent {
		stdout, stderr = os.Stdout, os.Stderr
	}

	tempOutputFile, err := os.CreateTemp("", "rutina")
	if err != nil {
		return "", err
	}
	tempOutputFilePath := tempOutputFile.Name()
	tempOutputFile.Close()
	defer os.Remove(tempOutputFilePath)

	env := append(os.Environ(), "RUTINA_OUTPUT="+tempOutputFilePath)

	var runErr error
	if strings.HasPrefix(script, "#!") {
		endIdx := strings.IndexAny(script, "\r\n")
		if endIdx == -1 {
			endIdx = len(script) - 1
		}
		split := strings.SplitN(strings.TrimSpace(script[2:endIdx]), " ", 2)
		cmdName := split[0]
		var args []string
		if len(split) > 1 {
			args = []string{split[1]}
		}
		cmd := exec.Command(cmdName, args...)
		cmd.Env = env
		cmd.Stdin = strings.NewReader(strings.TrimLeftFunc(script[endIdx:], unicode.IsSpace))
		cmd.Stdout, cmd.Stderr = stdout, stderr
		runErr = cmd.Run()
		if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
			runErr = s.checkExitCode(exitErr, exitErr.ExitCode(), state)
		} else if runErr != nil {
			runErr = fmt.Errorf("script: %w", runErr)
		}
	} else {
		shellRunner, err := interp.New(
			interp.Dir(state.RoutineDir()),
			interp.Params(args...),
			interp.StdIO(os.Stdin, stdout, stderr),
			interp.Env(expand.ListEnviron(env...)),
		)
		if err != nil {
			return "", fmt.Errorf("script: %w", err)
		}
		parsed, err := syntax.NewParser().Parse(strings.NewReader(fmt.Sprint(script)), "")
		if err != nil {
			return "", fmt.Errorf("script: %w", err)
		}
		runErr = shellRunner.Run(context.Background(), parsed)
		if status, ok := errors.AsType[interp.ExitStatus](err); ok {
			runErr = s.checkExitCode(err, int(status), state)
		} else if runErr != nil {
			runErr = fmt.Errorf("script: %w", runErr)
		}
	}
	output, err := os.ReadFile(tempOutputFilePath)
	if runErr == nil {
		runErr = err
	}
	return string(output), runErr
}

func (s *actionScript) Run(state *State) (any, error) {
	return s.run(state)
}

func init() {
	registerAtom("script", func() Action {
		return &actionScript{}
	})
}
