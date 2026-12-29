// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package rutinalib

import (
	"errors"
	"strings"
)

func isRelativeIncludePath(s string) bool {
	size := len(s)
	return size == 0 || s[0] == '.' &&
		(size == 1 || s[1] == '/' || s[1] == '.' &&
			(size == 2 || s[2] == '/'))
}

func checkIncludePath(s string) error {
	if strings.IndexByte(s, '\\') >= 0 {
		return errors.New("include path must not contain backward slashes (\\)")
	}
	if len(s) > 0 && s[0] == '/' {
		return errors.New("include path must not be absolute")
	}
	return nil
}
