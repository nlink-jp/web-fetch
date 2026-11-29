// Package mcp is web-fetch's stdio MCP server, speaking both eras of the
// protocol through nlink-jp/mcp (ADR-0004) and following the tool conventions
// of nlink-jp/mcptool (ADR-0005). Its tools carry annotations (readOnlyHint,
// openWorldHint), handed to mcptool as declared; a client that does not know
// them ignores them. The tool table is assembled in internal/app; each tool
// registers through Handler with its own argument struct.
//
// get_usage is canonical: the mcp-tactics skill deliberately documents no
// parameters, so the embedded manual is what an agent reads before its first
// call. Tool errors are structured JSON ({code, message, details}); an
// argument error is invalid_arguments or missing_argument naming the argument
// in details.argument.
//
// notifications/cancelled cancels the call's ctx, which stops its fetch. The
// server ends at end of input, answering every request that arrived, or on
// SIGINT or SIGTERM.
package mcp
