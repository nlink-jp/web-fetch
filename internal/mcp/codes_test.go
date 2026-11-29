package mcp

import "github.com/nlink-jp/web-fetch/internal/toolerr"

// toolCodes lists the error codes the packages behind the tools can surface,
// so the manual meta-test checks every one has recovery guidance. toolerr is
// the single vocabulary (RFP §2 error table).
// The engine's invalid_argument is left out: the tools answer it as
// mcptool's invalid_arguments.
func toolCodes() []string {
	var out []string
	for _, c := range toolerr.Codes() {
		if c != toolerr.CodeInvalidArgument {
			out = append(out, c)
		}
	}
	return out
}
