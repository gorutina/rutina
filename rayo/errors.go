package rayo

import (
	"bytes"
	"fmt"
	"slices"

	"github.com/goccy/go-yaml/token"
	"github.com/gorutina/rutina/rayo/tokens"
)

type Error interface {
	error
	GetRange() tokens.Range
	GetToken() *token.Token
}

type ErrorFunc func(Error)

type TypeInterpretationError struct {
	Range    tokens.Range
	Token    *token.Token
	Expected SchemaType
	Actual   SchemaType
}

func (e *TypeInterpretationError) GetRange() tokens.Range {
	return e.Range
}

func (e *TypeInterpretationError) GetToken() *token.Token {
	return e.Token
}

func (e *TypeInterpretationError) Error() string {
	return fmt.Sprintf("expected (valid) %s value, got %s", e.Expected, e.Actual)
}

type UnexpectedTypeError struct {
	Range    tokens.Range
	Token    *token.Token
	Expected SchemaType
	Actual   SchemaType
}

func (e *UnexpectedTypeError) GetRange() tokens.Range {
	return e.Range
}

func (e *UnexpectedTypeError) GetToken() *token.Token {
	return e.Token
}

func (e *UnexpectedTypeError) Error() string {
	return fmt.Sprintf("expected type %s, got %s", e.Expected, e.Actual)
}

type InvalidUnionTagError struct {
	Range  tokens.Range
	Token  *token.Token
	Actual *string
}

func (e *InvalidUnionTagError) GetRange() tokens.Range {
	return e.Range
}

func (e *InvalidUnionTagError) GetToken() *token.Token {
	return e.Token
}

func (e *InvalidUnionTagError) Error() string {
	if e.Actual == nil {
		return "unrecognized tag for disjunct union"
	}
	return fmt.Sprintf("unrecognized tag %q for disjunct union", *e.Actual)
}

type InvalidPropertyNameError struct {
	Range tokens.Range
	Token *token.Token
	Name  string
}

func (e *InvalidPropertyNameError) GetRange() tokens.Range {
	return e.Range
}

func (e *InvalidPropertyNameError) GetToken() *token.Token {
	return e.Token
}

func (e *InvalidPropertyNameError) Error() string {
	return fmt.Sprintf("unrecognized property %q", e.Name)
}

type MutuallyExclusivePropertiesError struct {
	Range         tokens.Range
	Token         *token.Token
	First, Second string
}

func (e *MutuallyExclusivePropertiesError) GetRange() tokens.Range {
	return e.Range
}

func (e *MutuallyExclusivePropertiesError) GetToken() *token.Token {
	return e.Token
}

func (e *MutuallyExclusivePropertiesError) Error() string {
	return fmt.Sprintf("properties %q and %q are mutually exclusive", e.First, e.Second)
}

type AliasNotFoundError struct {
	Range tokens.Range
	Token *token.Token
	Name  string
}

func (e *AliasNotFoundError) GetRange() tokens.Range {
	return e.Range
}

func (e *AliasNotFoundError) GetToken() *token.Token {
	return e.Token
}

func (e *AliasNotFoundError) Error() string {
	return fmt.Sprintf("unable to find alias %q", e.Name)
}

type DuplicateKeyError struct {
	Range tokens.Range
	Token *token.Token
	Name  string
}

func (e *DuplicateKeyError) GetRange() tokens.Range {
	return e.Range
}

func (e *DuplicateKeyError) GetToken() *token.Token {
	return e.Token
}

func (e *DuplicateKeyError) Error() string {
	return fmt.Sprintf("duplicate key %q", e.Name)
}

type MissingPropertyError struct {
	Range tokens.Range
	Token *token.Token
	Names []string
}

func (e *MissingPropertyError) GetRange() tokens.Range {
	return e.Range
}

func (e *MissingPropertyError) GetToken() *token.Token {
	return e.Token
}

func (e *MissingPropertyError) Error() string {
	if len(e.Names) == 1 {
		return fmt.Sprintf("missing required property %q", e.Names[0])
	}
	quoted := &bytes.Buffer{}
	for idx, name := range e.Names {
		if idx != 0 {
			fmt.Fprint(quoted, ", ")
		}
		fmt.Fprintf(quoted, "%q", name)
	}
	return fmt.Sprintf("missing at least one required property of %s", quoted)
}

type UnexpectedNullError struct {
	Range tokens.Range
	Token *token.Token
}

func (e *UnexpectedNullError) GetRange() tokens.Range {
	return e.Range
}

func (e *UnexpectedNullError) GetToken() *token.Token {
	return e.Token
}

func (e *UnexpectedNullError) Error() string {
	return "node must not be null"
}

type ScalarValidationError struct {
	Range tokens.Range
	Token *token.Token
	Err   error
}

func (e *ScalarValidationError) GetRange() tokens.Range {
	return e.Range
}

func (e *ScalarValidationError) GetToken() *token.Token {
	return e.Token
}

func (e *ScalarValidationError) Error() string {
	return e.Err.Error()
}

type EnumError struct {
	Range tokens.Range
	Token *token.Token
	Enum  []string
}

func (e *EnumError) GetRange() tokens.Range {
	return e.Range
}

func (e *EnumError) GetToken() *token.Token {
	return e.Token
}

func (e *EnumError) Error() string {
	return fmt.Sprintf("value needs to be %s", func() string {
		n := len(e.Enum)
		if n == 1 {
			return string(e.Enum[0])
		}
		expected := append(make([]string, 0, n), e.Enum...)
		slices.Sort(expected)
		var message string
		for idx, t := range expected[:n-1] {
			message += string(t)
			if idx == n-2 {
				message += " or " + string(expected[n-1])
				return message
			}
			message += ", "
		}
		panic("impossible")
	}())
}
