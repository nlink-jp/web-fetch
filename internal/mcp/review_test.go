package mcp

import (
	"testing"

	"github.com/nlink-jp/mcp/client"
	"github.com/nlink-jp/mcptool"
)

// Finding 9 of the pre-release review: an argument error names the argument,
// and get_usage is as strict as any tool.
func TestInvalidArgumentNamesTheArgumentAndGetUsageIsStrict(t *testing.T) {
	cl := openWith(t, New("test", echoTool(nil)), client.Options{})
	for _, tc := range []struct{ tool, args, arg string }{
		{"echo", `{"url":"x","typo":1}`, "typo"},
		{"echo", `{"url":"x","count":"three"}`, "count"},
		{ToolGetUsage, `{"verbose":true}`, "verbose"},
	} {
		if te := toolErr(t, cl, tc.tool, tc.args); te.Code != mcptool.CodeInvalidArguments || te.Details["argument"] != tc.arg {
			t.Errorf("%s %s: %+v, want argument %q", tc.tool, tc.args, te, tc.arg)
		}
	}
	rs := converse(t, New("test"), `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"get_usage","arguments":{}}}`)
	if contentText(t, result(t, rs[0])) != UsageDoc() {
		t.Error("get_usage with an empty object still returns the manual")
	}
}
