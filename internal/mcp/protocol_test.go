package mcp

import (
	"testing"

	"github.com/nlink-jp/mcp/client"
)

// The client that opens the server receives the instructions, whichever era
// it opens in.
func TestOpeningCarriesTheInstructions(t *testing.T) {
	cl := openWith(t, New("test", echoTool(nil)), client.Options{})
	if got := cl.Instructions(); got != Instructions {
		t.Errorf("instructions = %q, want the package's Instructions", got)
	}
}
