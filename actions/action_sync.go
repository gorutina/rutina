// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package actions

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/gorutina/rutina/actions/filesys"
	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
	. "github.com/gorutina/rutina/values"
	. "github.com/gorutina/rutina/yamldata"
)

// Atom sync copies a file or directory to "dest", or writes "content" there.
//
// "content" and "src" exclude each other. A trailing slash on a file source is
// an error. A trailing slash on "dest", or a dest that is already a directory,
// places a file under that directory using the source base name. A directory
// source without a trailing slash is copied as a subdirectory of "dest"; with a
// trailing slash, its contents are copied into "dest".
//
// "filter" applies to files and sees "path". "on_conflict" is a list of
// strategy and an optional "if"; the first matching strategy is used.
// Strategies are "fail", "skip", and "replace". "fail" is the default.
// "templating" renders copied files as Go templates when enabled.
type actionSync struct {
	Content    *StringExpression        `yaml:"content"`
	Src        filesys.PathChoice       `yaml:"src"`
	Dest       filesys.PathChoice       `yaml:"dest"`
	Filter     *Condition               `yaml:"filter,optional"`
	OnConflict filesys.ConflictHandlers `yaml:"on_conflict,optional"`
	Templating *filesys.FileTemplating  `yaml:"templating,optional"`
}

func (actionSync) MetaExamples() []string {
	return []string{`
- sync:
    dest: "entry::README.md"
    content: |-
      # Hello
- sync:
    src: "entry::templates/"
    dest: "entry::out/"
    templating: true
`}
}

func (s actionSync) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.HasProp("sync", rayo.Mapping(
		rayo.ReflectsFieldsOn(s, state, "content", "src", "dest", "on_conflict"),
		rayo.HasMutexGroup(
			rayo.ReferencesProps("content"),
			rayo.ConfiguresProp("src", rayo.WithDependent(
				rayo.ReflectsFieldsOn(s, state, "filter"),
				rayo.ReflectsFieldsOn(s, state, "templating"),
			)),
		),
	))
}

func (s *actionSync) UnmarshalYAML(ctx context.Context, unmarshal func(any) error) error {
	type A actionSync
	return UnmarshalFlat[any](ctx, unmarshal, "sync", "", (*A)(s))
}

func (s *actionSync) run(state *State) error {
	destRoot, dest, err := filesys.OpenRoot(state, &s.Dest)
	if err != nil {
		return err
	}
	if s.Content != nil {
		content, err := Eval(s.Content, state)
		if err != nil {
			return err
		}
		return filesys.Write(state,
			"virtual", strings.NewReader(content),
			dest, destRoot,
			s.OnConflict,
			nil,
		)
	}
	srcRaw, err := Eval(s.Src.Path, state)
	if err != nil {
		return err
	}
	destRaw, err := Eval(s.Dest.Path, state)
	if err != nil {
		return err
	}
	srcRoot, src, err := filesys.OpenRoot(state, &s.Src)
	if err != nil {
		return err
	}
	srcInfo, err := srcRoot.Stat(src)
	if err != nil {
		return err
	}
	if isFile := !srcInfo.IsDir(); isFile {
		if strings.HasSuffix(srcRaw, "/") {
			return errors.New("cannot sync path with trailing '/'; source is a file")
		}
		if strings.HasSuffix(destRaw, "/") {
			err := destRoot.MkdirAll(dest, 0o755)
			if err != nil {
				return err
			}
			return filesys.Copy(state, srcRoot, src, destRoot, filepath.Join(dest, filepath.Base(src)), s.OnConflict, false, s.Templating)
		}
		destInfo, err := destRoot.Stat(dest)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if destInfo == nil || !destInfo.IsDir() {
			err := destRoot.MkdirAll(filepath.Dir(dest), 0o755)
			if err != nil {
				return err
			}
			return filesys.Copy(state, srcRoot, src, destRoot, dest, s.OnConflict, false, s.Templating)
		}
		return filesys.Copy(state, srcRoot, src, destRoot, filepath.Join(dest, filepath.Base(src)), s.OnConflict, false, s.Templating)
	}
	if !strings.HasSuffix(srcRaw, "/") {
		dest = filepath.Join(dest, filepath.Base(src))
	}
	createdDirs := map[string]struct{}{}
	return fs.WalkDir(srcRoot.FS(), src, func(srcPath string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(srcPath, src)
		rel = strings.TrimPrefix(rel, "/")
		destPath := filepath.Join(dest, rel)
		if d.IsDir() {
			return nil
		}
		filter, err := EvalOrStatic(s.Filter, true, state.With("path", srcPath))
		if err != nil {
			return err
		}
		if !filter {
			return nil
		}
		dir := filepath.Dir(destPath)
		if _, ok := createdDirs[dir]; !ok {
			err := destRoot.MkdirAll(dir, 0o755)
			if err != nil {
				return err
			}
			createdDirs[dir] = struct{}{}
		}
		return filesys.Copy(state, srcRoot, srcPath, destRoot, destPath, s.OnConflict, false, s.Templating)
	})
}

func (s *actionSync) Run(state *State) (any, error) {
	return nil, s.run(state)
}

func init() {
	registerAtom("sync", func() Action {
		return &actionSync{}
	})
}
