// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package methods

import (
	"context"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/segmentio/encoding/json"
	"go.lsp.dev/jsonrpc2"
	"go.lsp.dev/protocol"
)

type pipeRWC struct {
	io.ReadCloser
	io.WriteCloser
}

func TestApplyContentChangesDistinguishesMissingAndZeroRange(t *testing.T) {
	o := &overlay{openContent: []byte("old")}
	o.applyContentChanges([]contentChange{{Text: "new"}})
	if got := string(o.openContentSnapshot()); got != "new" {
		t.Fatalf("full content change = %q, want %q", got, "new")
	}
	o.applyContentChanges([]contentChange{{Range: &protocol.Range{}, Text: "x"}})
	if got := string(o.openContentSnapshot()); got != "xnew" {
		t.Fatalf("zero-range insertion = %q, want %q", got, "xnew")
	}
}

func (p pipeRWC) Close() error {
	_ = p.ReadCloser.Close()
	return p.WriteCloser.Close()
}

func TestDidChangeAppliesMacroDictSnippetBeforeNextEdit(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "rutina.yaml")
	initial := "macros:\n" +
		"  person:\n" +
		"    compute: env(\"USER\")\n" +
		"\n" +
		"routines:\n" +
		"  greet:\n" +
		"    steps:\n" +
		"      - print: Hi ${{ vars.person }}\n"
	if err := os.WriteFile(path, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sr, cw := io.Pipe()
	cr, sw := io.Pipe()
	serverConn := jsonrpc2.NewConn(jsonrpc2.NewStream(pipeRWC{sr, sw}))
	clientConn := jsonrpc2.NewConn(jsonrpc2.NewStream(pipeRWC{cr, cw}))
	diagnostics := make(chan protocol.PublishDiagnosticsParams, 32)
	session, err := StartSession(ctx, serverConn)
	if err != nil {
		t.Fatal(err)
	}
	serverConn.Go(ctx, func(ctx context.Context, reply jsonrpc2.Replier, req jsonrpc2.Request) error {
		switch req.Method() {
		case protocol.MethodInitialize:
			return session.Initialize(ctx, reply, req, "test")
		case protocol.MethodTextDocumentDidOpen:
			return session.DidOpen(ctx, reply, req)
		case protocol.MethodTextDocumentDidChange:
			return session.DidChange(ctx, reply, req)
		case protocol.MethodSemanticTokensFull:
			return session.SemanticTokensFull(ctx, reply, req)
		default:
			return jsonrpc2.MethodNotFoundHandler(ctx, reply, req)
		}
	})
	clientConn.Go(ctx, func(ctx context.Context, reply jsonrpc2.Replier, req jsonrpc2.Request) error {
		if req.Method() == protocol.MethodTextDocumentPublishDiagnostics {
			var params protocol.PublishDiagnosticsParams
			if err := json.Unmarshal(req.Params(), &params); err != nil {
				return reply(ctx, nil, err)
			}
			select {
			case diagnostics <- params:
			default:
			}
			return reply(ctx, nil, nil)
		}
		return jsonrpc2.MethodNotFoundHandler(ctx, reply, req)
	})

	uri := protocol.DocumentURI((&url.URL{Scheme: "file", Path: path}).String())
	var initResult protocol.InitializeResult
	if _, err := clientConn.Call(ctx, protocol.MethodInitialize, protocol.InitializeParams{
		RootURI: protocol.DocumentURI((&url.URL{Scheme: "file", Path: dir}).String()),
	}, &initResult); err != nil {
		t.Fatal(err)
	}
	if _, err := clientConn.Call(ctx, protocol.MethodTextDocumentDidOpen, protocol.DidOpenTextDocumentParams{
		TextDocument: protocol.TextDocumentItem{URI: uri, LanguageID: "yaml", Version: 1, Text: initial},
	}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := clientConn.Call(ctx, protocol.MethodTextDocumentDidChange, protocol.DidChangeTextDocumentParams{
		TextDocument: protocol.VersionedTextDocumentIdentifier{Version: 2, TextDocumentIdentifier: protocol.TextDocumentIdentifier{URI: uri}},
		ContentChanges: []protocol.TextDocumentContentChangeEvent{{
			Range: protocol.Range{Start: protocol.Position{Line: 3}, End: protocol.Position{Line: 3}},
			Text:  "  greeting:\n    value:\n      name: null\n",
		}},
	}, nil); err != nil {
		t.Fatal(err)
	}

	final := "macros:\n" +
		"  person:\n" +
		"    compute: env(\"USER\")\n" +
		"  greeting:\n" +
		"    value:\n" +
		"      welcome: null\n" +
		"\n" +
		"routines:\n" +
		"  greet:\n" +
		"    steps:\n" +
		"      - print: Hi ${{ vars.person }}\n"
	if _, err := clientConn.Call(ctx, protocol.MethodTextDocumentDidChange, protocol.DidChangeTextDocumentParams{
		TextDocument: protocol.VersionedTextDocumentIdentifier{Version: 3, TextDocumentIdentifier: protocol.TextDocumentIdentifier{URI: uri}},
		ContentChanges: []protocol.TextDocumentContentChangeEvent{{
			Range: protocol.Range{
				Start: protocol.Position{Line: 5, Character: 6},
				End:   protocol.Position{Line: 5, Character: 10},
			},
			Text: "welcome",
		}},
	}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := clientConn.Call(ctx, protocol.MethodTextDocumentDidChange, struct {
		TextDocument   protocol.VersionedTextDocumentIdentifier `json:"textDocument"`
		ContentChanges []struct {
			Text string `json:"text"`
		} `json:"contentChanges"`
	}{
		TextDocument: protocol.VersionedTextDocumentIdentifier{Version: 4, TextDocumentIdentifier: protocol.TextDocumentIdentifier{URI: uri}},
		ContentChanges: []struct {
			Text string `json:"text"`
		}{{Text: final}},
	}, nil); err != nil {
		t.Fatal(err)
	}

	var tokens protocol.SemanticTokens
	if _, err := clientConn.Call(ctx, protocol.MethodSemanticTokensFull, protocol.SemanticTokensParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: uri},
	}, &tokens); err != nil {
		t.Fatal(err)
	}
	want := encodeTokens(tokensForExpressions([]byte(final)))
	if !reflect.DeepEqual(tokens.Data, want) {
		t.Fatalf("semantic tokens are based on the wrong document structure: got %v, want %v", tokens.Data, want)
	}

	deadline := time.NewTimer(changeScanDelay + 100*time.Millisecond)
	defer deadline.Stop()
	sawDiagnostics := false
	for {
		select {
		case params := <-diagnostics:
			if params.URI != uri {
				continue
			}
			sawDiagnostics = true
			if len(params.Diagnostics) != 0 {
				t.Fatalf("unexpected diagnostics for final macro dict snippet: %v", params.Diagnostics)
			}
		case <-deadline.C:
			if !sawDiagnostics {
				t.Fatal("expected publishDiagnostics for the edited document")
			}
			return
		}
	}
}
