package tokens

import (
	"fmt"

	"github.com/goccy/go-yaml/ast"
	"github.com/goccy/go-yaml/token"
)

type Token = token.Token

type Position struct {
	Line, Column int
}

func (p Position) String() string {
	return fmt.Sprintf("[%d:%d]", p.Line, p.Column)
}

type Range struct {
	Start, End Position
}

func newRange(start, end Position) Range {
	return Range{Start: start, End: end}
}

func tokenToPosition(tk *token.Token) Position {
	return Position{Line: tk.Position.Line, Column: tk.Position.Column}
}

func RangeForRaw(tk *Token, t ast.NodeType) Range {
	if tk == nil {
		pos := Position{Line: 1, Column: 1}
		return Range{Start: pos, End: pos}
	}
	start := tokenToPosition(tk)
	end := getEndPosition(start, tk.Origin)
	return newRange(start, end)
}

func RangeForNodeRaw(n ast.Node) Range {
	return RangeForRaw(n.GetToken(), n.Type())
}

func RangeFor(tk *Token, t ast.NodeType) Range {
	if tk == nil {
		pos := Position{Line: 1, Column: 1}
		return Range{Start: pos, End: pos}
	}
	if t == ast.MappingType {
		pos := tokenToPosition(getMappingParent(tk))
		return newRange(pos, pos)
	}
	if t == ast.SequenceType {
		pos := tokenToPosition(getSequenceParent(tk))
		return newRange(pos, pos)
	}
	start := tokenToPosition(tk)
	end := getEndPosition(start, tk.Origin)
	return newRange(start, end)
}

func RangeForNode(n ast.Node) Range {
	return RangeFor(n.GetToken(), n.Type())
}

func getMappingParent(tk *token.Token) *token.Token {
	if tk.Prev == nil {
		return tk
	}
	key := tk.Prev
	if key.Prev == nil {
		return tk
	}
	return tk.Prev
}

func getSequenceParent(tk *token.Token) *token.Token {
	if tk.Prev == nil {
		return tk
	}
	return tk.Prev
}

func getEndPosition(start Position, origin string) Position {
	var linesPending int
	var columnsPending int
	var foundPrintable bool

	for _, r := range origin {
		if r == ' ' {
			if foundPrintable {
				columnsPending++
			}
			continue
		}
		if r == '\r' || r == '\n' {
			if foundPrintable {
				linesPending++
				columnsPending = 1 - start.Column
			}
			continue
		}
		foundPrintable = true
		start.Line += linesPending
		start.Column += columnsPending + 1
		linesPending = 0
		columnsPending = 0
	}

	return start
}
