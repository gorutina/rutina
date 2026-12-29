// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package methods

import (
	"github.com/goccy/go-yaml/parser"
	"github.com/gorutina/rutina/rayo"
	"github.com/gorutina/rutina/rutinalib"
)

func rootSpecForFile(string) *rayo.Specification {
	// if name == rutinalib.ManifestFilename {
	// 	return rayo.SpecifyFromType[rutinalib.Manifest]()
	// }
	return rayo.SpecifyFromType[rutinalib.Namespace]()
}

func validateWithRayo(h *diagnosticHandler, path string, spec *rayo.Specification, src []byte) {
	if h == nil {
		return
	}
	h.Invalidate(path)
	file, err := parser.ParseBytes(src, parser.ParseComments)
	if err != nil || file == nil || len(file.Docs) == 0 {
		return
	}
	rayo.NewValidator(spec, rayo.ErrorFunc(func(err rayo.Error) {
		tokenRange := err.GetRange()
		h.Accept(&rutinalib.Diagnostic{
			File:       path,
			Type:       rutinalib.DiagnosticTypeRayo,
			Level:      rutinalib.DiagnosticLevelError,
			Range:      tokenRange,
			Token:      err.GetToken(),
			Message:    err.Error(),
			MessageRaw: err.Error(),
		})
	})).Validate(file.Docs[0].Body)
}
