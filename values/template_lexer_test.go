package values_test

import (
	"fmt"
	"testing"

	. "github.com/gorutina/rutina/values"
)

func TestTokenize(*testing.T) {
	original := `Received: "${{ '${{}}' }}".`
	decoded := "Received: \"${{ '${{}}' }}\"."
	lexer, err := NewTemplateLexer(original, decoded)
	if err != nil {
		panic(err)
	}
	var idx int
	for {
		tk := lexer.Next()
		fmt.Printf("[%d]", idx)
		if tk == nil {
			fmt.Println(" <EOF>")
			break
		}
		fmt.Println()
		fmt.Printf("  type: %v\n", tk.Type)
		fmt.Printf("  range: %v-%v\n", tk.From, tk.To)
		fmt.Printf("  value: %q\n", tk.Value)
		idx++
	}
}
