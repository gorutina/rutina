package values

import "fmt"

type TemplateTokenType string

const (
	TemplateStatic         TemplateTokenType = "Static"
	TemplateDelimiterStart TemplateTokenType = "DelimiterStart"
	TemplateDelimiterEnd   TemplateTokenType = "DelimiterEnd"
	TemplateExpression     TemplateTokenType = "Expression"
)

type TemplateToken struct {
	Type  TemplateTokenType
	Value string
	From  int
	To    int
}

func (t *TemplateToken) String() string {
	if t.Value == "" {
		return string(t.Type)
	}
	return fmt.Sprintf("%s(%#v)", t.Type, t.Value)
}
