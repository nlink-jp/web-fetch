package app

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/nlink-jp/mcptool"
	"github.com/nlink-jp/mcptool/tooltest"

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
