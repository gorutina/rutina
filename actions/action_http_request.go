// Copyright (C) Marco Bauer.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package actions

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/gorutina/rutina/rayo"
	. "github.com/gorutina/rutina/states"
	. "github.com/gorutina/rutina/values"
	. "github.com/gorutina/rutina/yamldata"
)

// Atom http_request sends an HTTP request and blocks until a response is
// available.
type actionHTTPRequest struct {
	URL     *StringExpression                   `yaml:"url"`
	Method  *StringExpression                   `yaml:"method,optional"`
	Headers *MapDynamic[RecursiveSlice[string]] `yaml:"headers,optional"`
	Body    *StringExpression                   `yaml:"body,optional"`
	Query   *MapDynamic[RecursiveSlice[string]] `yaml:"query,optional"`
	JSON    *Dynamic[any]                       `yaml:"json,optional"`
	Files   *SliceDynamic[string]               `yaml:"files,optional"`
}

func (actionHTTPRequest) MetaExamples() []string {
	return []string{`
- http_request:
    url: "https://backend.radiolise.com/api/v1/metadata"
    method: POST
    # "query" could also be "json". Or "body" for raw request bodies.
    query:
      url: "https://liveradio.swr.de/sw282p3/swr3/play.mp3"
    headers:
      X-My-Header: "my custom value"
    rescue:
      - print: "Unable to get any response: ${{ err.message }}"
      - return:

- steps:
    - compute: "it.json()"
    - print: |-
        Radio station is playing: ${{ it.title }}
        URL: ${{ it.url }}
  if: "it.ok"
  else:
    - print: |-
        Able to get a response, but server reported an error.
        Status: ${{ it.status }}
        Detail: ${{ it.tryJSON()?.detail }}
`}
}

func (r *actionHTTPRequest) UnmarshalYAML(ctx context.Context, unmarshal func(any) error) error {
	type A actionHTTPRequest
	return UnmarshalFlat[StringExpression](ctx, unmarshal, "http_request", "url", (*A)(r))
}

func (r actionHTTPRequest) MappingOption(state *rayo.SchemaState) rayo.MappingOption {
	return rayo.HasProp("http_request", MappingWithFreeForm(&r.URL, state, rayo.Group(
		rayo.ReflectsFieldsOn(r, state, "url", "method", "headers", "channel"),
		rayo.HasMutexGroup(rayo.ReflectsFieldsOn(r, state, "body", "query", "json", "files")),
	)))
}

func (r *actionHTTPRequest) run(state *State) (map[string]any, error) {
	reqURL, err := Eval(r.URL, state)
	if err != nil {
		return nil, err
	}
	method, err := EvalOrStatic(r.Method, "GET", state)
	if err != nil {
		return nil, err
	}
	reqHeaders, err := EvalOrZero(r.Headers, state)
	if err != nil {
		return nil, err
	}
	var reqBody io.Reader
	switch {
	case r.Body != nil:
		b, err := Eval(r.Body, state)
		if err != nil {
			return nil, err
		}
		reqBody = strings.NewReader(b)
	case r.Query != nil:
		query, err := Eval(r.Query, state)
		if err != nil {
			return nil, err
		}
		params := url.Values{}
		for k, q := range query {
			for _, v := range q.CollectValues() {
				params.Add(k, v)
			}
		}
		reqBody = strings.NewReader(params.Encode())
	case r.JSON != nil:
		v, err := Eval(r.JSON, state)
		if err != nil {
			return nil, err
		}
		b, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		reqBody = bytes.NewReader(b)
	case r.Files != nil:
		return nil, errors.New("request_url: files unimplemented")
	}
	req, err := http.NewRequest(method, reqURL, reqBody)
	if err != nil {
		return nil, err
	}
	for name, h := range reqHeaders {
		for _, v := range h.CollectValues() {
			req.Header.Add(name, v)
		}
	}
	if len(req.Header.Values("Content-Type")) == 0 {
		const charsetSuffix = ";charset=UTF-8"
		switch {
		case r.Query != nil:
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded"+charsetSuffix)
		case r.JSON != nil:
			req.Header.Set("Content-Type", "application/json"+charsetSuffix)
		}
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	headers := map[string]string{}
	for k, v := range res.Header {
		headers[k] = strings.Join(v, ", ")
	}
	return map[string]any{
		"Headers":    headers,
		"StatusCode": res.StatusCode,
		"Status":     res.Status,
		"OK":         200 <= res.StatusCode && res.StatusCode <= 299,
		"JSON": func() (any, error) {
			var v any
			err := json.Unmarshal(body, &v)
			return v, err
		},
		"TryJSON": func() any {
			var v any
			_ = json.Unmarshal(body, &v)
			return v
		},
		"Text": func() string {
			return string(body)
		},
		"Bytes": func() []byte {
			return body
		},
	}, nil
}

func (r *actionHTTPRequest) Run(state *State) (any, error) {
	return r.run(state)
}

func init() {
	registerAtom("http_request", func() Action {
		return &actionHTTPRequest{}
	})
}
