package mcp

import (
	"context"
	"testing"

	"github.com/nlink-jp/mcp/client"
	"github.com/nlink-jp/mcptool"
)

// A result that cannot be encoded is a defect in the server, reported as
// internal_error — not as the caller's argument error.
func TestAnUnencodableResultIsAnInternalError(t *testing.T) {
	bad := Tool{
		Name: "bad", Description: "Returns what JSON cannot hold.",
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		Register:    Handler(func(context.Context, struct{}) (any, error) { return make(chan int), nil }),
	}
	te := toolErr(t, openWith(t, New("test", bad), client.Options{}), "bad", `{}`)
	if te.Code != mcptool.CodeInternal || te.Message != "the result could not be encoded" {
		t.Errorf("%+v, want internal_error", te)
	}
}
