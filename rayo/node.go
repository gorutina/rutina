package rayo

import (
	"errors"
	"fmt"

	"github.com/goccy/go-yaml/ast"
)

type Node[T any] struct {
	value    T
	yamlNode ast.Node
}

func (v Node[T]) Value() T {
	return v.value
}

func (v Node[T]) YAMLNode() ast.Node {
	return v.yamlNode
}

func (v *Node[_]) UnmarshalYAML(decode func(any) error) error {
	return errors.Join(decode(&v.value), decode(&v.yamlNode))
}

func (v Node[T]) RayoSchema(state *SchemaState) *Schema {
	return SchemaOfType[T](state)
}

func (v Node[T]) String() string {
	return fmt.Sprint(v.value)
}
