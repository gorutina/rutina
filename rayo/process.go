package rayo

import (
	"encoding/base64"
	"fmt"
	"slices"
	"time"

	"github.com/goccy/go-yaml/ast"
	yamltoken "github.com/goccy/go-yaml/token"
	"github.com/gorutina/rutina/rayo/tokens"
)

type SchemaType uint

const (
	NeverType SchemaType = 0
	AnyType              = ^NeverType
)

const (
	NullType SchemaType = 1 << iota
	BooleanType
	IntegerType
	FloatType
	StringType
	TimestampType
	BinaryType
	SequenceType
	MappingType
)

const (
	NumberType = IntegerType | FloatType
	ScalarType = NullType | BooleanType | NumberType | StringType | TimestampType | BinaryType
)

func (t SchemaType) Has(h SchemaType) bool {
	return t&h != 0
}

func (t SchemaType) ToFlagSlice() []SchemaType {
	s := []SchemaType{}
	if t == AnyType {
		s = append(s, AnyType)
		return s
	}
	for current := NullType; current != MappingType<<1; current <<= 1 {
		if t.Has(current) {
			s = append(s, current)
		}
	}
	return s
}

func (t SchemaType) String() string {
	switch t {
	case AnyType:
		return "any"
	case NeverType:
		return "never"
	case NullType:
		return "null"
	case BooleanType:
		return "boolean"
	case IntegerType:
		return "integer"
	case FloatType:
		return "float"
	case StringType:
		return "string"
	case TimestampType:
		return "timestamp"
	case BinaryType:
		return "binary"
	case SequenceType:
		return "sequence"
	case MappingType:
		return "mapping"
	}
	flagSlice := t.ToFlagSlice()
	n := len(flagSlice)
	var message string
	for idx, t := range flagSlice[:n-1] {
		message += t.String()
		if idx == n-2 {
			message += " or " + flagSlice[n-1].String()
			return message
		}
		message += ", "
	}
	return message
}

type State struct {
	validator     *Validator
	anchorNodeMap map[string]ast.Node
}

func (s *State) Emit(err Error) {
	s.validator.failed = true
	if s.validator.handler != nil {
		s.validator.handler(err)
	}
}

func NewState(validator *Validator) *State {
	return &State{
		validator:     validator,
		anchorNodeMap: map[string]ast.Node{},
	}
}

var astToScalarType = map[ast.NodeType]SchemaType{
	ast.NullType:     NullType,
	ast.BoolType:     BooleanType,
	ast.IntegerType:  IntegerType,
	ast.FloatType:    FloatType,
	ast.InfinityType: FloatType,
	ast.NanType:      FloatType,
	ast.StringType:   StringType,
}

var reservedTagToScalarType = map[yamltoken.ReservedTagKeyword]SchemaType{
	yamltoken.NullTag:      NullType,
	yamltoken.BooleanTag:   BooleanType,
	yamltoken.IntegerTag:   IntegerType,
	yamltoken.FloatTag:     FloatType,
	yamltoken.StringTag:    StringType,
	yamltoken.TimestampTag: TimestampType,
	yamltoken.BinaryTag:    BinaryType,
}

var allowedTimestampFormats = []string{
	"2006-1-2T15:4:5.999999999Z07:00", // RFC3339Nano with short date fields.
	"2006-1-2t15:4:5.999999999Z07:00", // RFC3339Nano with short date fields and lower-case "t".
	"2006-1-2 15:4:5.999999999",       // space separated with no time zone
	"2006-1-2",                        // date only
}

func (s *State) checkType(expected SchemaType, t SchemaType, node ast.Node) bool {
	if !expected.Has(t) {
		var tk *tokens.Token
		if node != nil {
			tk = node.GetToken()
		}
		s.Emit(&TypeInterpretationError{
			Range:    tokens.RangeForNode(node),
			Token:    tk,
			Expected: expected,
			Actual:   t,
		})
		return false
	}
	return true
}

func checkTimestamp(value string) bool {
	for _, format := range allowedTimestampFormats {
		_, err := time.Parse(format, value)
		if err != nil {
			continue
		}
		return true
	}
	return false
}

func (s *State) processScalar(schema *Schema, t SchemaType, node ast.Node) {
	value := node.GetToken().Value
	if schema.enum != nil && !slices.Contains(schema.enum, value) {
		s.Emit(&EnumError{
			Range: tokens.RangeForNode(node),
			Token: node.GetToken(),
			Enum:  schema.enum,
		})
	}
	for _, matcher := range schema.customMatchers {
		if _, matches, err := matcher.Match(value, node); !matches {
			if err == nil {
				err = fmt.Errorf("unmet criteria: %s", matcher.Criteria())
			}
			s.Emit(&ScalarValidationError{
				Range: tokens.RangeForNode(node),
				Token: node.GetToken(),
				Err:   err,
			})
		}
	}
	switch t {
	case StringType:
		if schema.typ == AnyType || schema.typ.Has(StringType) {
			return
		}
		if schema.typ.Has(TimestampType) && checkTimestamp(node.(*ast.StringNode).Value) {
			return
		}
		if schema.typ.Has(BinaryType) {
			_, err := base64.StdEncoding.DecodeString(node.(*ast.StringNode).Value)
			if err == nil {
				return
			}
		}
		s.Emit(&TypeInterpretationError{
			Range:    tokens.RangeForNode(node),
			Token:    node.GetToken(),
			Expected: schema.typ,
			Actual:   StringType,
		})
	default:
		s.checkType(schema.typ, t, node)
	}
}

func (s *State) processNodeByType(schema *Schema, node ast.Node) {
	if !schema.resolved {
		panic("unresolved schema - cannot rely on state.SchemaOf(a) in b.RayoSchema if a and b share same type")
	}
	if schema.unrestricted {
		return
	}
	switch node := node.(type) {
	case *ast.LiteralNode:
		s.processScalar(schema, StringType, node.Value)
	case *ast.MappingNode:
		if s.checkType(schema.typ, MappingType, node) {
			s.processMapping(schema, node)
		}
	case *ast.SequenceNode:
		if s.checkType(schema.typ, SequenceType, node) {
			if schema.items == nil {
				return
			}
			for _, item := range node.Values {
				s.processNodeByType(schema.items, item)
			}
		}
	case *ast.AnchorNode:
		// do nothing
	case *ast.AliasNode:
		aliasName := node.Value.GetToken().Value
		n, ok := s.anchorNodeMap[aliasName]
		if !ok {
			s.Emit(&AliasNotFoundError{
				Range: tokens.RangeForNode(node.Value),
				Token: node.Value.GetToken(),
				Name:  aliasName,
			})
			return
		}
		s.processNodeByType(schema, n)
	case *ast.TagNode:
		if node.Directive != nil {
			return
		}
		t, isScalarTag := reservedTagToScalarType[yamltoken.ReservedTagKeyword(node.Start.Value)]
		if !isScalarTag {
			s.processNodeByType(schema, node.Value)
			return
		}
		s.processScalar(schema, t, node.Value)
	case ast.ScalarNode:
		s.processScalar(schema, astToScalarType[node.Type()], node)
	default:
		s.checkType(schema.typ, NullType, node)
	}
}
