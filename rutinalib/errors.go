// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package rutinalib

type YAMLError string

func (e YAMLError) Error() string {
	return string(e)
}

var (
	ErrDiagnostics YAMLError = "invalid Rutina files, see diagnostics"
	ErrYAMLDecode  YAMLError = "unable to decode YAML"
)
