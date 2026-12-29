package values

import (
	"errors"
	"strings"
)

const (
	templateStartTag, lengthTemplateStartTag = "${{", len(templateStartTag)
	templateEndTag, lengthTemplateEndTag     = "}}", len(templateEndTag)
)

func runesIndex(runes []rune, substring string, substringRuneCount int) int {
	for i := range len(runes) - substringRuneCount + 1 {
		if string(runes[i:i+substringRuneCount]) == substring {
			return i
		}
	}
	return -1
}

func (l *TemplateLexer) indexEndTagOutsideStrings(s []rune) int {
	var quote rune
	var escaped bool
	for idx, r := range s {
		if quote == 0 {
			if idx+lengthTemplateEndTag <= len(s) && string(s[idx:idx+lengthTemplateEndTag]) == templateEndTag {
				return idx
			}
			if l.lastType == TemplateDelimiterStart && (r == '"' || r == '\'' || r == '`') {
				quote = r
			}
			continue
		}
		if quote != '`' {
			if escaped {
				escaped = false
				continue
			}
			if r == '\\' {
				escaped = true
				continue
			}
		}
		if r == quote {
			quote = 0
		}
	}
	return -1
}

type TemplateLexer struct {
	lastType       TemplateTokenType
	original       []rune
	decoded        []rune
	lengthOriginal int
	lengthDecoded  int
	cursorOriginal int
	cursorDecoded  int
}

func countDelimiters(s string) int {
	return strings.Count(s, templateStartTag) + strings.Count(s, templateEndTag)
}

func NewTemplateLexer(original, decoded string) (*TemplateLexer, error) {
	if countDelimiters(original) != countDelimiters(decoded) {
		return nil, errors.New("template delimiters must not be escaped")
	}
	originalRunes := []rune(original)
	decodedRunes := []rune(decoded)
	return &TemplateLexer{
		original:       originalRunes,
		decoded:        decodedRunes,
		lengthOriginal: len(originalRunes),
		lengthDecoded:  len(decodedRunes),
	}, nil
}

func (l *TemplateLexer) addToken(t TemplateTokenType, lengthOriginal, lengthDecoded int) *TemplateToken {
	startOriginal := l.cursorOriginal
	startDecoded := l.cursorDecoded
	l.cursorOriginal += lengthOriginal
	l.cursorDecoded += lengthDecoded
	l.lastType = t
	if t == TemplateStatic {
		return &TemplateToken{
			Type:  TemplateStatic,
			Value: string(l.decoded[startDecoded:l.cursorDecoded]),
			From:  startOriginal,
			To:    l.cursorOriginal,
		}
	}
	return &TemplateToken{
		Type:  t,
		Value: string(l.original[startOriginal:l.cursorOriginal]),
		From:  startOriginal,
		To:    l.cursorOriginal,
	}
}

func (l *TemplateLexer) Next() *TemplateToken {
	if l.cursorDecoded == l.lengthDecoded {
		return nil
	}
	idxEndTagDecoded := l.indexEndTagOutsideStrings(l.decoded[l.cursorDecoded:])
	if idxEndTagDecoded < 0 {
		return l.addToken(TemplateStatic, l.lengthOriginal-l.cursorOriginal, l.lengthDecoded-l.cursorDecoded)
	}
	if l.lastType == TemplateDelimiterStart {
		idxEndTagOriginal := l.indexEndTagOutsideStrings(l.original[l.cursorOriginal:])
		for l.original[l.cursorOriginal] == ' ' {
			l.cursorOriginal++
			idxEndTagOriginal--
		}
		for l.decoded[l.cursorDecoded] == ' ' {
			l.cursorDecoded++
			idxEndTagDecoded--
		}
		lenExprOriginal := idxEndTagOriginal
		for l.original[l.cursorOriginal+lenExprOriginal-1] == ' ' {
			lenExprOriginal--
		}
		lenExprDecoded := idxEndTagDecoded
		for l.decoded[l.cursorDecoded+lenExprDecoded-1] == ' ' {
			lenExprDecoded--
		}
		if lenExprDecoded <= 0 {
			l.lastType = TemplateExpression
			return l.Next()
		}
		tk := l.addToken(TemplateExpression, lenExprOriginal, lenExprDecoded)
		l.cursorOriginal += idxEndTagOriginal - lenExprOriginal
		l.cursorDecoded += idxEndTagDecoded - lenExprDecoded
		return tk
	}
	if l.lastType == TemplateExpression {
		return l.addToken(TemplateDelimiterEnd, lengthTemplateEndTag, lengthTemplateEndTag)
	}
	afterStartTag := l.cursorOriginal + lengthTemplateStartTag
	if afterStartTag < l.lengthOriginal && string(l.original[l.cursorOriginal:afterStartTag]) == templateStartTag {
		return l.addToken(TemplateDelimiterStart, lengthTemplateStartTag, lengthTemplateStartTag)
	}
	idxStartTagOriginal := runesIndex(l.original[l.cursorOriginal:], templateStartTag, lengthTemplateStartTag)
	if idxStartTagOriginal < 0 {
		return l.addToken(TemplateStatic, l.lengthOriginal-l.cursorOriginal, l.lengthDecoded-l.cursorDecoded)
	}
	idxStartTagDecoded := runesIndex(l.decoded[l.cursorDecoded:], templateStartTag, lengthTemplateStartTag)
	if idxStartTagDecoded == 0 {
		l.cursorOriginal += idxStartTagOriginal
		return l.Next()
	}
	return l.addToken(TemplateStatic, idxStartTagOriginal, idxStartTagDecoded)
}
