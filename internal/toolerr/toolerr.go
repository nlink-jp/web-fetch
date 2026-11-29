// Package toolerr is the error vocabulary of web-fetch: one code per row of
// the RFP's error table, carried as {code, message, details} so a CLI can map
// it to an exit code and an MCP client can branch on it without parsing prose.
// The error type itself is nlink-jp/mcptool's (mcptool.NewError, Errorf, With;
// organization ADR-031, ADR-0005): every package behind the tools returns a
// *mcptool.Error with one of these codes. The CLI writes invalid_argument as
// it always has; the MCP tools answer it as mcptool's invalid_arguments.
package toolerr

import (
	"errors"

	"github.com/nlink-jp/mcptool"
)

// Codes. The strings are the contract; adding one is not a breaking change,
// renaming one is.
const (
	CodeInvalidArgument        = "invalid_argument"         // an argument out of range or of an unknown value (the CLI's code; MCP answers it as invalid_arguments)
	CodeInvalidURL             = "invalid_url"              // malformed, has userinfo, no host — in the input or a redirect target (details.hop)
	CodeSchemeNotAllowed       = "scheme_not_allowed"       // not http / https — in the input or a redirect target (details.hop)
	CodeAddressNotAllowed      = "address_not_allowed"      // resolves into the denied address domain (ADR-0001)
	CodeDNSFailed              = "dns_failed"               // resolution failed or answered with no addresses
	CodeConnectFailed          = "connect_failed"           // TCP / TLS failed on every vetted address
	CodeTimeout                = "timeout"                  // the deadline passed, a stalled body read included
	CodeTooManyRedirects       = "too_many_redirects"       // over [network] max_redirects
	CodeHTTPStatus             = "http_status"              // a non-2xx response, a 3xx without Location included
	CodeTooLarge               = "too_large"                // the decoded body passed [fetch] max_bytes, or its rendering passed the render budget
	CodeUnsupportedContentType = "unsupported_content_type" // a refused media type, or a non-gzip Content-Encoding
	CodeCharsetUnsupported     = "charset_unsupported"      // a declared charset label unknown to the decoder table
)

// Codes lists every code this package defines, for the manual meta-test.
func Codes() []string {
	return []string{
		CodeInvalidArgument, CodeInvalidURL, CodeSchemeNotAllowed, CodeAddressNotAllowed,
		CodeDNSFailed, CodeConnectFailed, CodeTimeout, CodeTooManyRedirects, CodeHTTPStatus,
		CodeTooLarge, CodeUnsupportedContentType, CodeCharsetUnsupported,
	}
}

// Code returns the error's code, or "" when err carries none.
func Code(err error) string {
	var e *mcptool.Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

// Detail returns one of the error's details, or nil.
func Detail(err error, key string) any {
	var e *mcptool.Error
	if errors.As(err, &e) && e.Details != nil {
		return e.Details[key]
	}
	return nil
}
