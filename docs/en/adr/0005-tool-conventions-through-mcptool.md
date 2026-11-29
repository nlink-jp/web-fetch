# ADR-0005: The tool conventions come from nlink-jp/mcptool

| Item | Value |
|-------|-----|
| Status | **Accepted** (2026-11-29) |
| Date | 2026-11-29 |
| Binds | web-fetch |
| Decision makers | nlink-jp maintainers |
| Triggered by | Organization ADR-031 (the MCP tool conventions live in one module, and servers stop copying them). Issue nlink-jp/web-fetch#2 |

> The Japanese text (`docs/ja/adr/0005-tool-conventions-through-mcptool.ja.md`) is the source; this is its translation.

## Context

ADR-0004 moved the protocol layer onto nlink-jp/mcp. The conventions above it stayed copied into this repository:
- the shell in `internal/mcp/server.go` (`handle`, `callTool`, `toolText`, `toolRawText`, `toolError`) and `StructuredError`
- `DecodeArgs`, `argNames`, `ArgError`, `ArgErrorf`
- `internal/toolerr`'s `Error` type, `New`, `Newf`, `With`, `Is`
- the start-up hook (`notifyContext`) and `(*Server).Serve`
- the three probes and the client-over-a-pipe tests

web-fetch and brave-search are siblings that move as a set (mcptool's migration policy §2, §7). Both assemble their tool table in `internal/app`; `internal/mcp` holds only the plumbing. web-fetch puts MCP annotations (`readOnlyHint`, `openWorldHint` and the rest) on every tool. mcptool's RFP had called these "new to the copies", which was wrong; mcptool v0.1.6 passes `Tool.Annotations` through (mcptool's design §2.2 item 6; the owner's decision, 2026-11-29).

## Decision

Follow mcptool's migration policy (`docs/en/migration.md`, up to v0.1.6). The items that apply here:

1. **Registering the tools (policy §2.1)**:
   - `mcp.Tool` carries `Register` in place of `Handle` (a function given the raw arguments). `mcp.Handler[A]` builds a `Register` that calls `mcptool.Add` over the argument struct `A`; `fetch` uses it. The shape is brave-search's ADR-0003.
   - `get_usage` is registered with `AddNoArgs`. Its schema has an empty `properties: {}`; it stays.
   - `Tool.Annotations` hands today's values to `mcptool.Tool.Annotations`. `tools/list` does not change (`mcpsnap` v0.1.6 records and compares annotations too).
   - `closeSchema` stays in `New`. The schemas' and the structs' sets of names matched (registration checks this).
   - `(*Server).Serve` gives way to `(*Server).Build`, which returns a `*mcptool.Server`. `New(version, tools…)` and `Tools()` keep their shape.
2. **The error type (policy §1)**: `internal/toolerr` becomes the codes plus `Code` and `Detail`, which read a code and a detail off an error. The type is `mcptool.Error`; the packages behind the tool build one with `mcptool.Errorf(toolerr.Code…, …).With(…)`. `With` returns a copy, so it is chained or assigned (every call today already was).
3. **Handlers and errors (policy §2.2)**: argument errors move from today's `invalid_argument` to mcptool's two codes (the user's decision, 2026-11-28).

| Failure | Code today | Code from now | details |
|---|---|---|---|
| `url` left out or `null` | `invalid_argument` | `missing_argument` (mcptool) | `argument: "url"` (none today) |
| `url` empty | `invalid_argument` | `invalid_arguments` | `argument: "url"` (none today) |
| `max_chars` out of range, a negative `offset`, an unknown `format` | `invalid_argument` | `invalid_arguments` | unchanged (`argument`, `allowed`) |
| An unknown name, a wrong type | `invalid_argument` | `invalid_arguments` (mcptool) | `argument: <name>` |
| Fetch failures | `invalid_url`, `scheme_not_allowed`, `address_not_allowed`, `dns_failed`, `connect_failed`, `timeout`, `too_many_redirects`, `http_status`, `too_large`, `unsupported_content_type`, `charset_unsupported` | unchanged | unchanged |
| The result cannot be encoded | `internal_error` | `internal_error` (mcptool) | — |
| An unclassified error | `invalid_argument` | `internal_error` (mcptool) | — |

   - The messages are today's (the engine's checks' too). A call with a required argument left out is refused by mcptool, so it is worded mcptool's `missing required argument "url"` (an empty `url` keeps today's `url is required`). An unknown name or a wrong type is worded mcptool's `unknown argument "…"` / `argument "…" must be …` instead of `json: unknown field "…"` or a sentence naming Go types. An encode failure is worded mcptool's `the result could not be encoded` instead of `encode result: …`.
   - The engine's checks already name the argument they refuse in `details.argument`. Their code stays `invalid_argument` for the CLI (`toolerr.CodeInvalidArgument`); the MCP layer (`toolError`) reads it as `invalid_arguments` and passes the message and details on as they are. The CLI's exit codes do not change, and neither do its error codes except for an unclassified error (the next item and the defects below).
   - Any other `mcptool.Error` keeps its code, message and details. Anything else is mcptool's `internal_error`; the CLI too writes an unclassified error as `internal_error`, and still ends as a failed fetch (exit 1); its line said `invalid_argument` while the run ended with 1 (see the defects below).
   - `get_usage` returns the manual as plain text, as before (`mcptool.Text`).
4. **The response budget**: the MCP layer has none (`max_chars` sets the size; `too_large` is the fetch's own cap). Nothing is out of scope.
5. **Serving (policy §2.3)**: `runMCP` builds the server with `(*Server).Build` and runs it with `serve.Run`. `notifyContext` goes; the signal test uses the `serve.NotifyContext` hook. mcptool's default options (`Workers` 1, `QueueDepth` 256, a log of Warn and above to stderr) are the values used until now (ADR-0004 decision 2). A handler's panic is still answered -32603 by the module, which goes on (ADR-0004 decision 8). A cancellation stops the fetch through the call's ctx, as before. `Serve`'s "refuse a nil input" check goes, since `serve.Run` takes nil as stdin.
6. **Tests (policy §5)**:
   - The tool tests sit on `tooltest`. The tests written as request lines stay, on a shim (`serveOverClient`) that turns each line into a call on a `tooltest` client.
   - `tooltest.ProbeMatrix` and `tooltest.SchemaContract` run against the real tool table (no tool returns a path). The annotations are pinned value by value.
   - That the annotations reach `tools/list` as declared is checked by today's test, unchanged.
   - Each failure code has a test at the MCP level. `missing_argument`, `invalid_arguments` (an unknown name, a name in another case, a wrong type, an empty `url`, the engine's `format`, `max_chars` and `offset`) and `internal_error` (an unclassified error, a result that cannot be encoded) are compared whole, message and details included. That error texts arrive on one line with `<`, `>` and `&` kept is compared too. Every mutant that renames an argument fails.
   - Before and after are compared with `mcpsnap` v0.1.6 (before: v0.3.0; every call the snapshot sends is refused while its arguments are read, so nothing is fetched).
7. **Dependency**: add `github.com/nlink-jp/mcptool` v0.1.6 or later (annotations need v0.1.6, which is the floor; mcptool's migration policy §2.1). `github.com/nlink-jp/mcp` becomes v0.4.0 (mcptool requires it).
8. **Version**: a minor bump (v0.4.0).

## What changes outside (from mcptool's detailed design §5.1)

- A value's JSON is on one line (no indentation). The values are the same. `<`, `>` and `&` in result values were never escaped (`SetEscapeHTML(false)`).
- `<`, `>` and `&` in error texts arrive unescaped: as they are, not as `\u003c`, `\u003e`, `\u0026`. The values are the same. Specifically: the URLs a fetch failure quotes (the final URL, a redirect target; a query string may hold `&`) and its `Content-Type`; the `url`, `final_url` and `cause` details; the checks' messages that quote the caller's value; mcptool's `unknown argument "…"`, which quotes the caller's name; `internal_error` texts (Go error strings).
- Argument errors take the codes in the table above; an unknown or wrong-typed one is worded as in 3 above.
- With several problems in one call, the first one reported may change (unknown → missing → type).
- The manual's (`usage.md`) recovery table is rewritten with the codes above.
- `tools/list` (annotations included) and the instructions do not change.

These changes are one commit: all of them follow from replacing the shell with mcptool and none can be had apart from the others.

## Defects found (closed by the migration; those fixed in a commit of their own say so)

- A failure that was neither the caller's nor the fetch's came back as `invalid_argument`, in MCP and in the CLI alike, telling the caller to fix arguments that were fine. It is `internal_error` (3 above).
- The CLI's error line (stderr) was written with `json.Marshal`, escaping `<`, `>` and `&`, against the repository's rule that JSON is unescaped in both faces. It is written unescaped, as the MCP tools answer (the values are the same).
- The MCP server's diagnostics (a stdin that cannot be read, a malformed request) went to the process's stderr, not to the stderr the `mcp` subcommand was given. `Server.Log` takes the subcommand's stderr (the `fix(mcp)` commit).

## Consequences

- `internal/mcp` keeps only a thin assembly over the tool table (`New`, `Handler`, `Build`, `toolError`) and the manual. `internal/toolerr` keeps only the list of codes and the readers.
- A defect in the conventions is fixed once in mcptool and arrives when the floor is raised.

## Alternatives considered

| Option | Why not |
|---|---|
| Keep today's shell and call mcptool inside it | The copy stays, and ADR-031 §6's check (no `ToolServer` built outside mcptool) fails |
| Drop the annotations | They would leave `tools/list`, and a client that acts on the hints could no longer tell the tool only reads (by the owner's decision, mcptool passes them through) |
| Make the engine's code `invalid_arguments` too | The CLI's error JSON would change. As in the sibling cve-lookup and others, the CLI keeps its code and the MCP layer reads it anew |

## References

- Organization ADR-031, ADR-030, ADR-021 §4
- nlink-jp/mcptool v0.1.6: `docs/en/migration.md`, `docs/en/design.md` §2.2, §5.1
- ADR-0002, ADR-0004, brave-search's ADR-0003
- Issue nlink-jp/web-fetch#2
