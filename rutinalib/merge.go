// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package rutinalib

import (
	"errors"
	"fmt"
	"maps"
)

func mergeMaps[M ~map[string]V, V any](name, namespace string, dst, src M, duplicates bool) error {
	var errs []error
	for k, v := range src {
		qualified := namespace + k
		if duplicates {
			dst[qualified] = v
			continue
		}
		if _, exists := dst[qualified]; exists {
			errs = append(errs, fmt.Errorf("duplicate %s %q", name, k))
		}
		dst[qualified] = v
	}
	return errors.Join(errs...)
}

func (dst *Namespace) mergeFrom(src *Namespace, namespace string, duplicates, withIncludes, flattenRoutines bool) error {
	var errs []error
	if withIncludes {
		errs = append(errs, mergeMaps("include name", "", dst.Includes, src.Includes, duplicates))
	}
	var routinePrefix, prefix string
	if namespace != "" {
		prefix = namespace + "."
		if !flattenRoutines {
			routinePrefix = prefix
		}
	}
	errs = append(errs,
		mergeMaps("meta property", "", dst.Meta, src.Meta, duplicates),
		mergeMaps("macro", "", dst.Macros, src.Macros, duplicates),
		mergeMaps("variable", "", dst.Variables, src.Variables, duplicates),
		mergeMaps("rule for variable", "", dst.VariableRules, src.VariableRules, duplicates),
	)
	maps.Copy(dst.childNamespaces, src.childNamespaces)
	if namespace != "" {
		for _, routine := range src.Routines {
			if routine != nil {
				routine.namespace = dst
			}
		}
	}
	errs = append(errs,
		mergeMaps("routine", routinePrefix, dst.Routines, src.Routines, duplicates),
		mergeMaps("style", prefix, dst.Styles, src.Styles, duplicates),
	)
	return errors.Join(errs...)
}
