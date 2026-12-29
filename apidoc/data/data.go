// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package data

import "github.com/goccy/go-yaml/ast"

type Documentation struct {
	Definitions map[string]*Definition `yaml:"definitions"`
	Document    map[string]*Definition `yaml:"document"`
}

type Definition struct {
	Use []string `yaml:"use"`
	Doc string   `yaml:"doc"`
}

func (d *Definition) UnmarshalYAML(unmarshal func(any) error) error {
	var node ast.Node
	err := unmarshal(&node)
	if err != nil {
		return err
	}
	switch node.Type() {
	case ast.MappingType:
		type D Definition
		return unmarshal((*D)(d))
	default:
		return unmarshal(&d.Doc)
	}
}
