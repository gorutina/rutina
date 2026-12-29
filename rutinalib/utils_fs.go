// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package rutinalib

import (
	"iter"
	"os"
)

func FindSameFile(orig string, comp iter.Seq[string]) (bool, *os.PathError) {
	fiOrig, err := os.Stat(orig)
	if err != nil {
		return false, err.(*os.PathError)
	}
	for path := range comp {
		fiCurrent, err := os.Stat(path)
		if err != nil {
			return false, err.(*os.PathError)
		}
		if os.SameFile(fiOrig, fiCurrent) {
			return true, nil
		}
	}
	return false, nil
}
