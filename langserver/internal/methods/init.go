// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package methods

import (
	"context"
	"fmt"

	"github.com/segmentio/encoding/json"
	"go.lsp.dev/jsonrpc2"
	"go.lsp.dev/protocol"
)

var capabilities = protocol.ServerCapabilities{
	TextDocumentSync: protocol.TextDocumentSyncOptions{
		OpenClose: true,
		Change:    protocol.TextDocumentSyncKindIncremental,
	},
	SemanticTokensProvider: semanticTokensOptions{
		Legend: protocol.SemanticTokensLegend{
			TokenTypes:     tokenTypes,
			TokenModifiers: []protocol.SemanticTokenModifiers{},
		},
		Full: true,
	},
	CompletionProvider: &protocol.CompletionOptions{
		TriggerCharacters: []string{"$"},
		ResolveProvider:   true,
	},
	HoverProvider: true,
}

func (s *Session) Initialize(ctx context.Context, reply jsonrpc2.Replier, req jsonrpc2.Request, version string) error {
	var params protocol.InitializeParams
	if err := json.Unmarshal(req.Params(), &params); err != nil {
		return reply(ctx, nil, fmt.Errorf("%s: %w", jsonrpc2.ErrParse, err))
	}
	s.applyWorkspaceRoots(params)

	return reply(ctx, protocol.InitializeResult{
		Capabilities: capabilities,
		ServerInfo: &protocol.ServerInfo{
			Name:    "rutina",
			Version: version,
		},
	}, nil)
}
