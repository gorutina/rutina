package rayo

import "github.com/goccy/go-yaml/ast"

type CustomSchemaType interface {
	RayoSchema(state *SchemaState) *Schema
}

type anchorVisitor struct {
	anchorNodeMap map[string]ast.Node
}

func (v *anchorVisitor) Visit(n ast.Node) ast.Visitor {
	if n, isAnchor := n.(*ast.AnchorNode); isAnchor {
		v.anchorNodeMap[n.Name.GetToken().Value] = n.Value
	}
	return v
}

type Validator struct {
	failed  bool
	schema  *Schema
	handler ErrorFunc
}

func (v *Validator) Specification() *Specification {
	return (*Specification)(v.schema)
}

func (v *Validator) ResetStatus() {
	v.failed = false
}

func (v *Validator) OK() bool {
	return !v.failed
}

func (v *Validator) Validate(node ast.Node) bool {
	if document, isDocument := node.(*ast.DocumentNode); isDocument {
		node = document.Body
	}
	state := NewState(v)
	ast.Walk(&anchorVisitor{state.anchorNodeMap}, node)
	state.processNodeByType(v.schema, node)
	return !v.failed
}

func NewValidator(s *Specification, h ErrorFunc) *Validator {
	if s == nil {
		panic("schema is nil")
	}
	return &Validator{
		schema:  (*Schema)(s),
		handler: h,
	}
}

func Validate(node ast.Node, s *Specification, h ErrorFunc) bool {
	return NewValidator(s, h).Validate(node)
}
