// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package rutinalib

import (
	"errors"
	"path/filepath"
)

func LoadCurrentDir(fsys FS, dir string) ([]string, error) {
	entries, err := fsys.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	filtered := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if IsRutinaFile(name) {
			filtered = append(filtered, name)
		}
	}
	return filtered, nil
}

func (p *FileProcessor) LoadRutinaDir(dir string) (string, []string, error) {
	files, err := LoadCurrentDir(p.fsys, dir)
	if err != nil {
		return "", nil, err
	}
	if len(files) != 0 {
		return dir, files, nil
	}
	parentDir := filepath.Dir(dir)
	if dir == parentDir {
		return "", nil, errors.New("no rutina files found")
	}
	return p.LoadRutinaDir(parentDir)
}
