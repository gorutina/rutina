// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package langserver

import (
	"context"
	"io"
	"os"

	"github.com/gorutina/rutina/langserver/internal/methods"
	"go.lsp.dev/jsonrpc2"
	"go.lsp.dev/protocol"
)

type stdioTransport struct {
	io.Reader
	io.Writer
}

func (*stdioTransport) Close() error {
	return nil
}

func newStdioTransport() *stdioTransport {
	return &stdioTransport{
		Reader: os.Stdin,
		Writer: os.Stdout,
	}
}

func run(ctx context.Context, transport io.ReadWriteCloser, version string) error {
	stream := jsonrpc2.NewStream(transport)
	conn := jsonrpc2.NewConn(stream)
	s, err := methods.StartSession(ctx, conn)
	if err != nil {
		return err
	}
	conn.Go(ctx, func(ctx context.Context, reply jsonrpc2.Replier, req jsonrpc2.Request) error {
		switch req.Method() {
		case protocol.MethodInitialize:
			return s.Initialize(ctx, reply, req, version)
		case protocol.MethodTextDocumentDidOpen:
			return s.DidOpen(ctx, reply, req)
		case protocol.MethodTextDocumentDidChange:
			return s.DidChange(ctx, reply, req)
		case protocol.MethodTextDocumentDidClose:
			return s.DidClose(ctx, reply, req)
		case protocol.MethodSemanticTokensFull:
			return s.SemanticTokensFull(ctx, reply, req)
		case protocol.MethodTextDocumentCompletion:
			return s.Completion(ctx, reply, req)
		case protocol.MethodCompletionItemResolve:
			return s.CompletionItemResolve(ctx, reply, req)
		case protocol.MethodTextDocumentHover:
			return s.Hover(ctx, reply, req)
		case protocol.MethodShutdown:
			return reply(ctx, nil, nil)
		case protocol.MethodExit:
			os.Exit(0)
			return nil
		}
		return jsonrpc2.MethodNotFoundHandler(ctx, reply, req)
	})
	select {
	case <-conn.Done():
		return conn.Err()
	case <-ctx.Done():
		return nil
	}
}

func RunStdio(ctx context.Context, version string) error {
	return run(ctx, newStdioTransport(), version)
}
