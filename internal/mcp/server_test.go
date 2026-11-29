package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/nlink-jp/mcp/client"
	"github.com/nlink-jp/mcptool"

	"github.com/nlink-jp/web-fetch/internal/toolerr"
)

type echoArgs struct {
	URL   string `json:"url"`
	Count int    `json:"count"`
}

// echoTool exercises the protocol layer: strict argument decoding, a required
// argument, an injected failure, and a payload with characters JSON would
// otherwise HTML-escape.
func echoTool(fail error) Tool {
	return Tool{
		Name:        "echo",
		Description: "Echoes its arguments back, for exercising the protocol layer in tests.",
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"url": map[string]any{"type": "string"}, "count": map[string]any{"type": "integer"}},
			"required":   []string{"url"},
		},
		Annotations: map[string]any{"readOnlyHint": true, "openWorldHint": true},
		Register: Handler(func(_ context.Context, a echoArgs) (any, error) {
			if fail != nil {
				return nil, fail
			}
			return map[string]any{"url": a.URL, "text": "<b>bold</b> & more"}, nil
		}),
	}
}

// converse replays request lines through a client open on s and returns
// every response in order.
func converse(t *testing.T, s *Server, lines ...string) []map[string]any {
	t.Helper()
	out := serveOverClient(t, openWith(t, s, client.Options{}), strings.Join(lines, "\n"))
	var rs []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		if line == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("non-JSON line: %q", line)
		}
		rs = append(rs, m)
	}
	return rs
}

func result(t *testing.T, resp map[string]any) map[string]any {
	t.Helper()
	r, ok := resp["result"].(map[string]any)
	if !ok {
		t.Fatalf("no result in %v", resp)
	}
	return r
}

func contentText(t *testing.T, r map[string]any) string {
	t.Helper()
	blocks, _ := r["content"].([]any)
	if len(blocks) != 1 {
		t.Fatalf("want one content block, got %v", r["content"])
	}
	b := blocks[0].(map[string]any)
	return b["text"].(string)
}

func TestInitializeReportsRevisionNameAndInstructions(t *testing.T) {
	s := New("v0.0.1")
	rs := converse(t, s, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`)
	r := result(t, rs[0])
	info := r["serverInfo"].(map[string]any)
	if info["name"] != ServerName || info["version"] != "v0.0.1" {
		t.Errorf("serverInfo = %v", info)
	}
	if instr, _ := r["instructions"].(string); !strings.Contains(instr, "get_usage") {
		t.Errorf("instructions must point at get_usage: %q", instr)
	}
}

func TestToolsListCarriesAnnotationsAndGetUsage(t *testing.T) {
	s := New("test", echoTool(nil))
	rs := converse(t, s, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	tools := result(t, rs[0])["tools"].([]any)
	if len(tools) != 2 {
		t.Fatalf("want echo + get_usage, got %d tools", len(tools))
	}
	seen := map[string]bool{}
	for _, raw := range tools {
		def := raw.(map[string]any)
		name := def["name"].(string)
		seen[name] = true
		ann, ok := def["annotations"].(map[string]any)
		if !ok {
			t.Errorf("%s has no annotations in tools/list", name)
			continue
		}
		if _, ok := ann["readOnlyHint"]; !ok {
			t.Errorf("%s annotations lack readOnlyHint: %v", name, ann)
		}
	}
	if !seen["echo"] || !seen[ToolGetUsage] {
		t.Errorf("tools listed: %v", seen)
	}
}

func TestGetUsageReturnsTheManualAsRawText(t *testing.T) {
	s := New("test")
	rs := converse(t, s, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"get_usage","arguments":{}}}`)
	text := contentText(t, result(t, rs[0]))
	if text != UsageDoc() {
		t.Error("get_usage must return usage.md verbatim, not JSON-wrapped")
	}
}

func TestToolResultIsJSONWithoutHTMLEscaping(t *testing.T) {
	s := New("test", echoTool(nil))
	rs := converse(t, s, `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"echo","arguments":{"url":"https://example.org/"}}}`)
	r := result(t, rs[0])
	if r["isError"] == true {
		t.Fatalf("unexpected error: %v", r)
	}
	text := contentText(t, r)
	if text != `{"text":"<b>bold</b> & more","url":"https://example.org/"}` {
		t.Errorf("page text must not be HTML-escaped inside the JSON: %s", text)
	}
	var back map[string]any
	if err := json.Unmarshal([]byte(text), &back); err != nil || back["url"] != "https://example.org/" {
		t.Errorf("result is not the JSON payload: %s (%v)", text, err)
	}
}

// An unknown name and a wrong type are invalid_arguments, a required argument
// left out is missing_argument; each names the argument (ADR-0005).
func TestArgumentErrorsNameTheArgument(t *testing.T) {
	cl := openWith(t, New("test", echoTool(nil)), client.Options{})
	for _, tc := range []struct{ args, code, arg, msg string }{
		{`{"url":"x","typo":1}`, mcptool.CodeInvalidArguments, "typo", `unknown argument "typo"`},
		{`{"URL":"x"}`, mcptool.CodeInvalidArguments, "URL", `unknown argument "URL"`},
		{`{}`, mcptool.CodeMissingArgument, "url", `missing required argument "url"`},
		{`{"url":"x","count":"three"}`, mcptool.CodeInvalidArguments, "count", `argument "count" must be an integer`},
	} {
		te := toolErr(t, cl, "echo", tc.args)
		if te.Code != tc.code || te.Details["argument"] != tc.arg || te.Message != tc.msg {
			t.Errorf("%s: %+v, want %s naming %s: %q", tc.args, te, tc.code, tc.arg, tc.msg)
		}
	}
}

// An error with a toolerr code keeps its code, message and details; the
// engine's invalid_argument is answered as invalid_arguments with its
// details; anything else is internal_error, its text as it is.
func TestCodedErrorsSurfaceCodeAndDetails(t *testing.T) {
	for _, tc := range []struct {
		fail error
		code string
	}{
		{mcptool.NewError(toolerr.CodeAddressNotAllowed, "resolves to a <loopback> & address").With("host", "localhost").With("class", "loopback"), toolerr.CodeAddressNotAllowed},
		{mcptool.NewError(toolerr.CodeInvalidArgument, "max_chars must be between 1000 and 200000 (got 5)").With("argument", "max_chars").With("allowed", []int{1000, 200000}), mcptool.CodeInvalidArguments},
	} {
		me := tc.fail.(*mcptool.Error)
		te := toolErr(t, openWith(t, New("test", echoTool(tc.fail)), client.Options{}), "echo", `{"url":"x"}`)
		got, _ := json.Marshal(te.Details)
		want, _ := json.Marshal(me.Details)
		if te.Code != tc.code || te.Message != me.Message || string(got) != string(want) {
			t.Errorf("%s: %+v", me.Code, te)
		}
	}
	te := toolErr(t, openWith(t, New("test", echoTool(errors.New("boom <&>"))), client.Options{}), "echo", `{"url":"x"}`)
	if te.Code != mcptool.CodeInternal || te.Message != "boom <&>" || te.Details != nil {
		t.Errorf("plain error mapping: %+v", te)
	}
	rs := converse(t, New("test", echoTool(mcptool.NewError(toolerr.CodeDNSFailed, "a & b"))),
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"echo","arguments":{"url":"x"}}}`)
	if text := contentText(t, result(t, rs[0])); text != `{"code":"dns_failed","message":"a & b"}` {
		t.Errorf("error text = %s", text)
	}
}

// A handler that panics must not end the server (code-audit run-2,
// 2026-11-08: a page-authored <meta> attribute panicked the extractor and
// the stdio process with it). The panic is a tool error, and the next
// request is served.
func TestAHandlerPanicIsAnsweredAndTheServerGoesOn(t *testing.T) {
	bomb := Tool{
		Name: "bomb", Description: "Panics, for the recover test.",
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		Annotations: map[string]any{"readOnlyHint": true, "openWorldHint": false},
		Register: Handler(func(context.Context, struct{}) (any, error) {
			var s []byte
			_ = s[23:] // slice bounds out of range, as the extractor did
			return nil, nil
		}),
	}
	s := New("test", bomb, echoTool(nil))
	rs := converse(t, s,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"bomb","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"echo","arguments":{"url":"x"}}}`,
	)
	if len(rs) != 2 {
		t.Fatalf("want 2 replies, got %d: %v", len(rs), rs)
	}
	// The protocol layer answers a panic with -32603 and goes on (it used to
	// be recovered here into an internal_error tool result).
	e, _ := rs[0]["error"].(map[string]any)
	if e == nil || int(e["code"].(float64)) != -32603 {
		t.Errorf("a panic must be answered -32603: %v", rs[0])
	}
	if msg, _ := e["message"].(string); strings.Contains(msg, "out of range") || strings.Contains(msg, "runtime error") {
		t.Errorf("the panic value must not reach the model: %q", msg)
	}
	if contentText(t, result(t, rs[1])) == "" || result(t, rs[1])["isError"] == true {
		t.Errorf("the request after the panic was not served: %v", rs[1])
	}
}

// An unknown tool is the protocol module's to refuse (-32602); it no longer
// reaches callTool as an isError result.
func TestUnknownToolIsAProtocolError(t *testing.T) {
	rs := converse(t, New("test", echoTool(nil)),
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"nope","arguments":{}}}`)
	e, _ := rs[0]["error"].(map[string]any)
	if e == nil || int(e["code"].(float64)) != -32602 {
		t.Errorf("unknown tool: %v, want -32602", rs[0])
	}
}
