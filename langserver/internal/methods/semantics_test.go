package methods

import (
	"testing"

	"go.lsp.dev/protocol"
)

func TestTokensForExpressionsOnlyOnEvaluables(t *testing.T) {
	src := []byte("" +
		"routines:\n" +
		"  init:\n" +
		"    steps:\n" +
		"    - print: hello, ${{ foo + 1 }}\n" +
		"    - compute: bar.baz\n" +
		"    - if: 1+1==2\n" +
		"    - var: \"${{ foo }}\"\n" +
		"    - inject_into:\n" +
		"        project_path: '${{ vars.x }}'\n" +
		"      match: 'foo(bar)+'\n" +
		"      text: '${{ opts.n }}'\n" +
		"      group: ${{ 1 }}\n" +
		"      entire_line: ${{ true }}\n" +
		"    - print: |\n" +
		"        hello ${{ block.val }}\n")
	got := tokensForExpressions(src)

	wantTypes := []protocol.SemanticTokenTypes{
		protocol.SemanticTokenKeyword,  // ${{
		protocol.SemanticTokenVariable, // foo
		protocol.SemanticTokenOperator, // +
		protocol.SemanticTokenNumber,   // 1
		protocol.SemanticTokenKeyword,  // }}
		protocol.SemanticTokenVariable, // bar
		protocol.SemanticTokenOperator, // .
		protocol.SemanticTokenVariable, // baz
		protocol.SemanticTokenNumber,   // 1
		protocol.SemanticTokenOperator, // +
		protocol.SemanticTokenNumber,   // 1
		protocol.SemanticTokenOperator, // ==
		protocol.SemanticTokenNumber,   // 2
		protocol.SemanticTokenKeyword,  // ${{ path
		protocol.SemanticTokenVariable, // vars
		protocol.SemanticTokenOperator, // .
		protocol.SemanticTokenVariable, // x
		protocol.SemanticTokenKeyword,  // }}
		protocol.SemanticTokenRegexp,   // foo(bar)+
		protocol.SemanticTokenKeyword,  // ${{ text
		protocol.SemanticTokenVariable, // opts
		protocol.SemanticTokenOperator, // .
		protocol.SemanticTokenVariable, // n
		protocol.SemanticTokenKeyword,  // }}
		protocol.SemanticTokenKeyword,  // ${{ group
		protocol.SemanticTokenNumber,   // 1
		protocol.SemanticTokenKeyword,  // }}
		protocol.SemanticTokenKeyword,  // ${{ entire_line
		protocol.SemanticTokenVariable, // true
		protocol.SemanticTokenKeyword,  // }}
		protocol.SemanticTokenKeyword,  // ${{ block
		protocol.SemanticTokenVariable, // block
		protocol.SemanticTokenOperator, // .
		protocol.SemanticTokenVariable, // val
		protocol.SemanticTokenKeyword,  // }}
	}
	if len(got) != len(wantTypes) {
		t.Fatalf("len=%d types=%v want %v", len(got), dumpTokens(got), wantTypes)
	}
	for i, typ := range wantTypes {
		if got[i].typ != typ {
			t.Fatalf("token %d type=%s want %s (%v)", i, got[i].typ, typ, dumpTokens(got))
		}
	}
}

func TestBlockScalarStopsBeforeSiblingKey(t *testing.T) {
	src := []byte("" +
		"routines:\n" +
		"  init:\n" +
		"    steps:\n" +
		"      - pipe:\n" +
		"          - if: |-\n" +
		"              \"not it\"\n" +
		"            steps:\n" +
		"              - print: Projekt \"${{ vars.init_filename }}\" fehlt.\n")
	got := tokensForExpressions(src)
	want := []protocol.SemanticTokenTypes{
		protocol.SemanticTokenString,   // "not it"
		protocol.SemanticTokenKeyword,  // ${{
		protocol.SemanticTokenVariable, // vars
		protocol.SemanticTokenOperator, // .
		protocol.SemanticTokenVariable, // init_filename
		protocol.SemanticTokenKeyword,  // }}
	}
	if len(got) != len(want) {
		t.Fatalf("len=%d types=%v want %v", len(got), dumpTokens(got), want)
	}
	for i, typ := range want {
		if got[i].typ != typ {
			t.Fatalf("token %d type=%s want %s (%v)", i, got[i].typ, typ, dumpTokens(got))
		}
	}
}

func TestBangFalseTemplate(t *testing.T) {
	src := []byte("" +
		"routines:\n" +
		"  _test:\n" +
		"    pipe:\n" +
		"      - value:\n" +
		"          ok: '${{ !false }}'\n")
	got := tokensForExpressions(src)
	want := []protocol.SemanticTokenTypes{
		protocol.SemanticTokenKeyword,  // ${{
		protocol.SemanticTokenOperator, // !
		protocol.SemanticTokenVariable, // false
		protocol.SemanticTokenKeyword,  // }}
	}
	if len(got) != len(want) {
		t.Fatalf("len=%d types=%v want %v", len(got), dumpTokens(got), want)
	}
	for i, typ := range want {
		if got[i].typ != typ {
			t.Fatalf("token %d type=%s want %s (%v)", i, got[i].typ, typ, dumpTokens(got))
		}
	}
}

func TestPrintUnderPipeTemplate(t *testing.T) {
	src := []byte("" +
		"routines:\n" +
		"  test:\n" +
		"    pipe:\n" +
		"      - routine: '_test'\n" +
		"      - print: 'Ergebnis: ${{ it }}'\n")
	got := tokensForExpressions(src)
	want := []protocol.SemanticTokenTypes{
		protocol.SemanticTokenKeyword,  // ${{
		protocol.SemanticTokenVariable, // it
		protocol.SemanticTokenKeyword,  // }}
	}
	if len(got) != len(want) {
		t.Fatalf("len=%d types=%v want %v", len(got), dumpTokens(got), want)
	}
	for i, typ := range want {
		if got[i].typ != typ {
			t.Fatalf("token %d type=%s want %s (%v)", i, got[i].typ, typ, dumpTokens(got))
		}
	}
}

func TestForMatrixSequenceItemTemplate(t *testing.T) {
	src := []byte("" +
		"routines:\n" +
		"  platforms:\n" +
		"    matrix:\n" +
		"      os:\n" +
		"        - 'linux ${{ 1+1 }}'\n" +
		"        - 'macos'\n")
	got := tokensForExpressions(src)
	want := []protocol.SemanticTokenTypes{
		protocol.SemanticTokenKeyword,  // ${{
		protocol.SemanticTokenNumber,   // 1
		protocol.SemanticTokenOperator, // +
		protocol.SemanticTokenNumber,   // 1
		protocol.SemanticTokenKeyword,  // }}
	}
	if len(got) != len(want) {
		t.Fatalf("len=%d types=%v want %v", len(got), dumpTokens(got), want)
	}
	for i, typ := range want {
		if got[i].typ != typ {
			t.Fatalf("token %d type=%s want %s (%v)", i, got[i].typ, typ, dumpTokens(got))
		}
	}
}

func TestPathChoiceTemplate(t *testing.T) {
	src := []byte("" +
		"routines:\n" +
		"  init:\n" +
		"    steps:\n" +
		"    - exists: 'cwd::${{ vars.x }}'\n" +
		"    - exists: app::foo\n")
	got := tokensForExpressions(src)
	want := []protocol.SemanticTokenTypes{
		protocol.SemanticTokenNamespace, // cwd
		protocol.SemanticTokenOperator,  // ::
		protocol.SemanticTokenKeyword,   // ${{
		protocol.SemanticTokenVariable,  // vars
		protocol.SemanticTokenOperator,  // .
		protocol.SemanticTokenVariable,  // x
		protocol.SemanticTokenKeyword,   // }}
		protocol.SemanticTokenNamespace, // app
		protocol.SemanticTokenOperator,  // ::
	}
	if len(got) != len(want) {
		t.Fatalf("len=%d types=%v want %v", len(got), dumpTokens(got), want)
	}
	for i, typ := range want {
		if got[i].typ != typ {
			t.Fatalf("token %d type=%s want %s (%v)", i, got[i].typ, typ, dumpTokens(got))
		}
	}
}

func TestRoutineFlagsTemplate(t *testing.T) {
	src := []byte("" +
		"routines:\n" +
		"  caller:\n" +
		"    steps:\n" +
		"      - routines.myroutine: ${{ flags }}\n")
	got := tokensForExpressions(src)
	want := []protocol.SemanticTokenTypes{
		protocol.SemanticTokenKeyword,  // ${{
		protocol.SemanticTokenVariable, // flags
		protocol.SemanticTokenKeyword,  // }}
	}
	if len(got) != len(want) {
		t.Fatalf("len=%d types=%v want %v", len(got), dumpTokens(got), want)
	}
	for i, typ := range want {
		if got[i].typ != typ {
			t.Fatalf("token %d type=%s want %s (%v)", i, got[i].typ, typ, dumpTokens(got))
		}
	}
}

func TestMultibyteKeyDoesNotPanic(t *testing.T) {
	src := []byte("日本語AUTHORS: ${{ DEFAULT_AUTHORS }}\n")
	got := tokensForExpressions(src)
	if len(got) == 0 {
		t.Fatal("expected tokens for multibyte key")
	}
	if got[0].column != len([]rune("日本語AUTHORS: ")) || got[0].typ != protocol.SemanticTokenKeyword {
		t.Fatalf("first token %+v", got[0])
	}
}

func dumpTokens(ts []*semanticToken) []string {
	out := make([]string, len(ts))
	for i, t := range ts {
		out[i] = string(t.typ)
	}
	return out
}
