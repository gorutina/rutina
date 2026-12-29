// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package rutinalib

import (
	"io/fs"
	"os"
	"strings"
)

type FS interface {
	fs.FS
	ReadDir(name string) ([]fs.DirEntry, error)
	ReadFile(name string) ([]byte, error)
}

type realFS struct{}

func (realFS) Open(name string) (fs.File, error) {
	return os.Open(name)
}

func (realFS) ReadDir(name string) ([]fs.DirEntry, error) {
	return os.ReadDir(name)
}

func (realFS) ReadFile(name string) ([]byte, error) {
	return os.ReadFile(name)
}

var RealFS FS = realFS{}

const (
	KnownFilename   = "rutina.yaml"
	KnownFilePrefix = "rutina."
	YAMLExtension   = ".yaml"
)

func IsRutinaFile(name string) bool {
	if name == KnownFilename {
		return true
	}
	return strings.HasPrefix(name, KnownFilePrefix) &&
		strings.HasSuffix(name, YAMLExtension)
}
