// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package rutinalib

type FileProcessor struct {
	fsys              FS
	diagnosticHandler DiagnosticHandler
}

func NewFileProcessor(fsys FS, diagnosticHandler DiagnosticHandler) *FileProcessor {
	if fsys == nil {
		fsys = RealFS
	}
	if diagnosticHandler == nil {
		diagnosticHandler = DiagnosticDiscarder
	}
	return &FileProcessor{
		fsys:              fsys,
		diagnosticHandler: diagnosticHandler,
	}
}
