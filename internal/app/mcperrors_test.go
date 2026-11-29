package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/nlink-jp/mcptool"
	"github.com/nlink-jp/mcptool/tooltest"

	"github.com/nlink-jp/web-fetch/internal/config"
	mcpsrv "github.com/nlink-jp/web-fetch/internal/mcp"
	"github.com/nlink-jp/web-fetch/internal/toolerr"
)

// The fetch tool's refusals, at the tool: a url left out is mcptool's
// missing_argument, an empty one the handler's own invalid_arguments, and the
// engine's range checks arrive as invalid_arguments with their details —
// code, message and details compared whole. None of them fetches anything.
func TestFetchRefusalsAreAnsweredWhole(t *testing.T) {
	isolate(t)
	cl, _ := openTools(t)
	for _, tc := range []struct {
		args, code, msg string
		details         map[string]any
	}{
		{`{}`, mcptool.CodeMissingArgument, `missing required argument "url"`, map[string]any{"argument": "url"}},
		{`{"url":""}`, mcptool.CodeInvalidArguments, "url is required", map[string]any{"argument": "url"}},
		{`{"url":"http://127.0.0.1:1/","max_chars":5}`, mcptool.CodeInvalidArguments, "max_chars must be between 1000 and 200000 (got 5)",
			map[string]any{"argument": "max_chars", "allowed": []any{float64(1000), float64(200000)}}},
		{`{"url":"http://127.0.0.1:1/","format":"pdf"}`, mcptool.CodeInvalidArguments, `format must be one of markdown, text, raw (got "pdf")`,
			map[string]any{"allowed": []any{"markdown", "text", "raw"}, "argument": "format"}},
		{`{"url":"http://127.0.0.1:1/","offset":-1}`, mcptool.CodeInvalidArguments, "offset cannot be negative (got -1)",
			map[string]any{"argument": "offset", "allowed": "0 or more"}},
	} {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		res, err := cl.CallTool(ctx, ToolFetch, json.RawMessage(tc.args), nil)
		cancel()
		if err != nil {
			t.Fatal(err)
		}
		te, ok := tooltest.ToolError(res)
		got, _ := json.Marshal(te.Details)
		want, _ := json.Marshal(tc.details)
		if !ok || te.Code != tc.code || te.Message != tc.msg || string(got) != string(want) {
			t.Errorf("%s: %+v, want %s %q %s", tc.args, te, tc.code, tc.msg, want)
		}
	}
}

// The CLI writes the error's own code — invalid_argument as it always has —
// and an error nothing classified as internal_error.
func TestTheCLIWritesTheErrorsOwnCode(t *testing.T) {
	e := mcptool.NewError(toolerr.CodeInvalidArgument, "bad <&>").With("argument", "format")
	got := structuredError(e)
	d, _ := got["details"].(map[string]any)
	if len(got) != 3 || got["code"] != "invalid_argument" || got["message"] != "bad <&>" || len(d) != 1 || d["argument"] != "format" {
		t.Errorf("coded: %v", got)
	}
	got = structuredError(errors.New("boom"))
	if len(got) != 2 || got["code"] != "internal_error" || got["message"] != "boom" {
		t.Errorf("plain: %v", got)
	}
}

// The CLI's error line keeps < > & as written (CLAUDE.md: JSON is unescaped
// in both faces), and an error nothing classified ends the run as a failed
// fetch (1), not a usage error.
func TestTheCLIErrorLineIsUnescapedAndExitsByCode(t *testing.T) {
	var errb bytes.Buffer
	if code := failFetch(&errb, mcptool.NewError(toolerr.CodeInvalidURL, "a=1&b=<2>").With("url", "http://x/?a=1&b=<2>")); code != exitError ||
		errb.String() != `{"code":"invalid_url","details":{"url":"http://x/?a=1&b=<2>"},"message":"a=1&b=<2>"}`+"\n" {
		t.Errorf("code %d, line %q", code, errb.String())
	}
	errb.Reset()
	if code := failFetch(&errb, errors.New("boom")); code != exitFetch || errb.String() != `{"code":"internal_error","message":"boom"}`+"\n" {
		t.Errorf("unclassified: code %d, line %q", code, errb.String())
	}
}

// The tools' annotations, value by value: a fetch reads only and reaches the
// open web; get_usage reads only and reaches nothing.
func TestTheAnnotationsSayWhatTheToolsDo(t *testing.T) {
	srv := mcpsrv.New("t", tools(config.Defaults(), "t")...)
	want := map[string]string{
		ToolFetch:   `{"destructiveHint":false,"idempotentHint":true,"openWorldHint":true,"readOnlyHint":true}`,
		"get_usage": `{"idempotentHint":true,"openWorldHint":false,"readOnlyHint":true}`,
	}
	for _, tl := range srv.Tools() {
		got, _ := json.Marshal(tl.Annotations)
		if string(got) != want[tl.Name] {
			t.Errorf("%s: annotations %s, want %s", tl.Name, got, want[tl.Name])
		}
	}
	if len(srv.Tools()) != len(want) {
		t.Errorf("tools: %d, want %d", len(srv.Tools()), len(want))
	}
}

// The real tool table against the three probe clients and ADR-021 §10's
// schema contract (no tool returns a path; no retired spelling).
func TestTheRealToolsMeetTheContract(t *testing.T) {
	isolate(t)
	build := func(t testing.TB) *mcptool.Server {
		ms, err := mcpsrv.New("t", tools(config.Defaults(), "t")...).Build()
		if err != nil {
			t.Fatal(err)
		}
		return ms
	}
	tooltest.ProbeMatrix(t, build)
	tooltest.SchemaContract(t, build(t), tooltest.Contract{})
}
