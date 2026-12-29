package rayomicro_test

import (
	"fmt"
	"testing"

	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/ast"
	"github.com/gorutina/rutina/rayo"
	rayomicro "github.com/gorutina/rutina/rayo/micro"
)

var schema = rayo.Mapping(
	rayo.HasProp("hello", rayo.Mapping(
		rayo.HasProp("world", rayo.SequenceOf(rayo.Enum("yes", "no"))),
		rayo.HasExtraProps(rayo.Any),
	)),
)

var validator = rayo.NewValidator(rayo.SpecifyFromSchema(schema), func(err rayo.Error) {
	fmt.Println(err.GetRange().Start, err)
})

func TestValidation(*testing.T) {
	var n ast.Node
	err := yaml.Unmarshal([]byte(`${{ expr }}`), &n)
	if err != nil {
		panic(err)
	}
	rayomicro.Validate(validator, n, map[string]any{
		"hello": map[string]any{
			"world": []any{"yes", "ok"},
			"ok":    "then",
		},
	})
}
