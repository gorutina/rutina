// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package filesys

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"

	"github.com/google/renameio/v2"
	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
	. "github.com/gorutina/rutina/values"
)

type ConflictStrategy string

const (
	ConflictStrategyFail    ConflictStrategy = "fail"
	ConflictStrategySkip    ConflictStrategy = "skip"
	ConflictStrategyReplace ConflictStrategy = "replace"
)

func (ConflictStrategy) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.Which(
		rayo.HasType(rayo.StringType),
		rayo.IsEnum(
			string(ConflictStrategyFail),
			string(ConflictStrategySkip),
			string(ConflictStrategyReplace),
		),
	)
}

type PathOptionType int

const (
	PathOptionSelf PathOptionType = iota + 1
	PathOptionEntry
	PathOptionTemp
	PathOptionWorkdir
	PathOptionFSRoot
	PathOptionUserHome
)

type PathChoice struct {
	Path *StringExpression
}

func (PathChoice) RayoSchema(state *rayo.SchemaState) *rayo.Schema {
	return rayo.SchemaOfType[StringExpression](state).Which(rayo.HasName("PathChoice"))
}

func (c *PathChoice) UnmarshalYAML(unmarshal func(any) error) error {
	c.Path = new(StringExpression)
	return unmarshal(c.Path)
}

type ConflictHandler struct {
	Strategy ConflictStrategy `yaml:"strategy"`
	If       *Condition       `yaml:"if,optional"`
}

type ConflictHandlers Sequence[*ConflictHandler]

func (h ConflictHandlers) handle(state *State, root *os.Root, dest string) (bool, error) {
	strategy := ConflictStrategyFail
	for _, handler := range h {
		met, err := EvalOrStatic(handler.If, true, state)
		if err != nil {
			return false, err
		}
		if met {
			strategy = handler.Strategy
			break
		}
	}
	if strategy == ConflictStrategyReplace {
		return false, nil
	}
	exists, err := Exists(root, dest)
	if err != nil {
		return false, err
	}
	if exists && strategy == ConflictStrategyFail {
		return false, fmt.Errorf("file %q already exists", filepath.Base(dest))
	}
	return exists, nil
}

func Exists(root *os.Root, p string) (bool, error) {
	_, err := root.Stat(p)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}

func Copy(
	state *State,
	sourceRoot *os.Root, source string,
	destRoot *os.Root, dest string,
	onConflict ConflictHandlers,
	removeSource bool,
	templating *FileTemplating,
) error {
	sourceFile, err := sourceRoot.Open(source)
	if err != nil {
		return err
	}
	err = Write(state, source, sourceFile, dest, destRoot, onConflict, templating)
	if err != nil {
		return err
	}
	sourceFile.Close()
	if removeSource {
		return sourceRoot.RemoveAll(source)
	}
	return nil
}

func Write(state *State,
	source string, sourceFile io.Reader,
	dest string, destRoot *os.Root,
	onConflict ConflictHandlers,
	templating *FileTemplating,
) error {
	if onConflict != nil {
		skipped, err := onConflict.handle(state, destRoot, dest)
		if skipped || err != nil {
			return err
		}
	}
	reader, err := templating.handle(state, source, sourceFile)
	if err != nil {
		return err
	}
	t, err := renameio.NewPendingFile(dest,
		renameio.WithRoot(destRoot),
		renameio.WithExistingPermissions(),
	)
	if err != nil {
		return err
	}
	defer t.Cleanup()
	_, err = io.Copy(t, reader)
	if err != nil {
		return err
	}
	return t.CloseAtomicallyReplace()
}

var tempDirValue atomic.Value

func OpenRoot(state *State, c *PathChoice) (*os.Root, string, error) {
	var root *os.Root
	var err error
	subPath, err := Eval(c.Path, state)
	if err != nil {
		return nil, "", err
	}
	optionType := PathOptionEntry
	for _, it := range [...]struct {
		prefix string
		option PathOptionType
	}{
		{"self::", PathOptionSelf},
		{"cwd::", PathOptionWorkdir},
		{"fs_root::", PathOptionFSRoot},
		{"user_home::", PathOptionUserHome},
		{"temp::", PathOptionTemp},
		{"entry::", PathOptionEntry},
	} {
		if s, found := strings.CutPrefix(subPath, it.prefix); found {
			subPath = s
			optionType = it.option
			break
		}
	}
	switch optionType {
	case PathOptionFSRoot:
		root, err = os.OpenRoot("/")
	case PathOptionTemp:
		tempDir := tempDirValue.Load()
		if tempDir == nil {
			var err error
			tempDir, err = os.MkdirTemp("", "rutina")
			if err != nil {
				return nil, "", err
			}
			tempDirValue.Store(tempDir)
		}
		root, err = os.OpenRoot(tempDir.(string))
	case PathOptionUserHome:
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, "", err
		}
		root, err = os.OpenRoot(home)
	case PathOptionEntry:
		root, err = os.OpenRoot(state.EntryDir())
	case PathOptionSelf, PathOptionWorkdir:
		root, err = os.OpenRoot(state.RoutineDir())
	default:
		panic("impossible")
	}
	if err != nil {
		return nil, "", err
	}
	defer func() {
		if err != nil {
			root.Close()
		}
	}()
	rootPath := root.Name()
	base := rootPath
	switch optionType {
	case PathOptionEntry:
		base = state.EntryDir()
	case PathOptionSelf:
		if filepath.IsAbs(subPath) {
			return root, filepath.Join(".", subPath), nil
		}
		base = state.RoutineDir()
	case PathOptionWorkdir:
		wd, err := os.Getwd()
		if err != nil {
			return nil, "", err
		}
		base = wd
	}
	p, err := filepath.Rel(rootPath, filepath.Join(base, subPath))
	if err != nil {
		return nil, "", err
	}
	return root, p, nil
}

func Cleanup() error {
	v := tempDirValue.Load()
	if v == nil {
		return nil
	}
	_ = os.RemoveAll(v.(string))
	return nil
}
