# ADR-0005: ツールの作法を nlink-jp/mcptool にする

| 項目 | 値 |
|-------|-----|
| Status | **Accepted**（2026-11-29） |
| Date | 2026-11-29 |
| Binds | web-fetch |
| Decision makers | nlink-jp maintainers |
| Triggered by | 組織 ADR-031（MCP のツールの作法を 1 つのモジュールに置き、サーバは写すのをやめる）。issue nlink-jp/web-fetch#2 |

## Context

ADR-0004 で、プロトコル層を nlink-jp/mcp に移した。その上の作法は、このリポに写したままだった。
- `internal/mcp/server.go` の殻（`handle`・`callTool`・`toolText`・`toolRawText`・`toolError`）と `StructuredError`
- `DecodeArgs`・`argNames`・`ArgError`・`ArgErrorf`
- `internal/toolerr` の `Error` 型・`New`・`Newf`・`With`・`Is`
- 起動の差し替え口（`notifyContext`）と `(*Server).Serve`
- 探り 3 種と管の上のクライアントの試験

web-fetch は brave-search と組の兄弟である（mcptool の移行の方針 §2・§7）。どちらも、ツールの表を `internal/app` で組み立て、`internal/mcp` は道具立てだけを持つ。web-fetch は、どのツールにも MCP の annotations（`readOnlyHint`・`openWorldHint` など）を付けている。mcptool の RFP はこれを「写しに無い」としていたが誤りで、mcptool v0.1.6 で `Tool.Annotations` を素通しするようにした（mcptool の設計 §2.2 の 6、利用者の判断 2026-11-29）。

## Decision

mcptool の移行の方針（`docs/ja/migration.ja.md`、v0.1.6 まで）に従う。このリポに当てはまる項目は次のとおり。

1. **ツールの登録（方針 §2.1）**:
   - `mcp.Tool` は `Handle`（生の引数を受け取る関数）の代わりに `Register` を持つ。`mcp.Handler[A]` が、引数の構造体 `A` で `mcptool.Add` を呼ぶ `Register` を作る。`fetch` はこれを使う。形は brave-search の ADR-0003 と同じである。
   - `get_usage` は `AddNoArgs` で登録する。いまのスキーマは空の `properties: {}` を持つ。そのまま残す。
   - `Tool.Annotations` は、いまと同じ値を `mcptool.Tool.Annotations` に渡す。`tools/list` は変わらない（`mcpsnap` v0.1.6 は annotations も記録して比べる）。
   - `closeSchema` は `New` に残す。スキーマと構造体の名前の集合は一致していた（登録が確かめる）。
   - `(*Server).Serve` は `(*Server).Build` に替わり、`*mcptool.Server` を返す。`New(version, tools…)`・`Tools()` の形は残す。
2. **エラーの型（方針 §1）**: `internal/toolerr` は、コードの定数と、誤りからコードと details を読む `Code`・`Detail` だけのパッケージになる。誤りの型は `mcptool.Error` で、ツールの後ろのパッケージは `mcptool.Errorf(toolerr.Code…, …).With(…)` で作る。`With` は写しを返すので、鎖でつなぐか、代入して使う（いまの呼び出しは、どれもそうしていた）。
3. **ハンドラとエラー（方針 §2.2）**: 引数の誤りは、いまの `invalid_argument` から mcptool の 2 つのコードにそろえる（利用者の判断、2026-11-28）。

| 失敗 | いまのコード | これからのコード | details |
|---|---|---|---|
| `url` が無い・`null` | `invalid_argument` | `missing_argument`（mcptool） | `argument: "url"`（いまは無い） |
| `url` が空 | `invalid_argument` | `invalid_arguments` | `argument: "url"`（いまは無い） |
| 範囲の外の `max_chars`・負の `offset`・未知の `format` | `invalid_argument` | `invalid_arguments` | いまのまま（`argument`・`allowed`） |
| 未知の名前・型の誤り | `invalid_argument` | `invalid_arguments`（mcptool） | `argument: <名前>` |
| 取得の失敗 | `invalid_url`・`scheme_not_allowed`・`address_not_allowed`・`dns_failed`・`connect_failed`・`timeout`・`too_many_redirects`・`http_status`・`too_large`・`unsupported_content_type`・`charset_unsupported` | いまのまま | いまのまま |
| 結果を書き出せない | `internal_error` | `internal_error`（mcptool） | — |
| 分類できない誤り | `invalid_argument` | `internal_error`（mcptool） | — |

   - 文言は、いまの文をそのまま使う（エンジンの検査の文も、そのまま）。必須の引数が無い呼び出しは mcptool が断るので、その文言は mcptool の `missing required argument "url"` になる（空の `url` は、いまの `url is required` のまま）。未知の名前・型の誤りの文言は、`json: unknown field "…"`・Go の型の名前を含む文から、mcptool の `unknown argument "…"`・`argument "…" must be …` になる。結果を書き出せないときの文言は、`encode result: …` から mcptool の `the result could not be encoded` になる。
   - エンジンの検査は、いまも断った引数の名前を `details.argument` に持たせている。そのコードは CLI のために `invalid_argument` のまま残す（`toolerr.CodeInvalidArgument`）。MCP の層（`toolError`）は、それを `invalid_arguments` に読み替え、文と details はそのまま返す。CLI の終了コードは変わらない。誤りのコードも、分類できない誤り（下の項と不具合の節）を除いて変わらない。
   - ほかの `mcptool.Error` は、そのコード・文・details のまま返す。どちらでもない誤りは、mcptool の `internal_error` にする。CLI も、分類できない誤りを `internal_error` と書く。終了コードは、これまでどおり取得の失敗の 1 である（いままでは、行には `invalid_argument` と書きながら 1 で終えていた。下の不具合）。
   - `get_usage` は、これまでどおり説明書を平文で返す（`mcptool.Text`）。
4. **応答の上限**: MCP の層に上限は無い（大きさは `max_chars` が決め、`too_large` は取得の上限である）。範囲外のものは無い。
5. **起動（方針 §2.3）**: `runMCP` は `(*Server).Build` でサーバを作り、`serve.Run` で動かす。`notifyContext` は消す。信号の試験は `serve.NotifyContext` の差し替え口で行う。mcptool の既定の選択肢（`Workers` 1、`QueueDepth` 256、Warn 以上を stderr に出すログ）は、いままでの値と同じである（ADR-0004 の決定 2）。ハンドラの panic には、これまでどおりモジュールが -32603 で答えて続ける（ADR-0004 の決定 8）。取り消しは、これまでどおり呼び出しの ctx で取得を止める。`Serve` の「入力が nil なら断る」検査は、`serve.Run` が nil を標準入力として扱うので消す。
6. **試験（方針 §5）**:
   - ツールの試験は `tooltest` の上に置く。手書きの行で書いた試験は、行を `tooltest` のクライアントの呼び出しに変える土台（`serveOverClient`）の上で残す。
   - `tooltest.ProbeMatrix` と `tooltest.SchemaContract` を、本物のツールの表に当てる（パスを返すツールは無い）。annotations は値まで押さえる。
   - annotations が宣言どおりに `tools/list` に届くことを、いまの試験のまま確かめる。
   - 失敗のコードごとに、MCP の上の試験を置く。`missing_argument`・`invalid_arguments`（未知の名前・大文字小文字の違う名前・型の誤り、空の `url`、エンジンの `format`・`max_chars`・`offset`）・`internal_error`（分類できない誤り・書き出せない結果）は、文言と details まで全体で比べる。誤りの文が 1 行で、`<`・`>`・`&` を残して届くことも比べる。引数の名前を書き換えた変異は全て落ちる。
   - 移行の前後は `mcpsnap` v0.1.6 で突き合わせる（前の記録は v0.3.0。送る呼び出しは、どれも引数の読み取りで断られ、取得は起きない）。
7. **依存**: `github.com/nlink-jp/mcptool` v0.1.6 以上を足す（annotations を渡すので下限は v0.1.6。mcptool の移行の方針 §2.1）。`github.com/nlink-jp/mcp` は v0.4.0 になる（mcptool が求める）。
8. **版**: minor を上げる（v0.4.0）。

## 外から見える変化（mcptool の詳細設計 §5.1 から）

- 値の JSON が 1 行になる（字下げをやめる）。値は同じ。結果の値の `<`・`>`・`&` は、いままでも逃がしていなかった（`SetEscapeHTML(false)`）。
- 誤りの文の `<`・`>`・`&` が逃がされずに届く。`\u003c`・`\u003e`・`\u0026` ではなく、そのまま届く。値は同じ。具体的には、取得の失敗の文が引用する URL（最終の URL・リダイレクト先。問い合わせの文字列は `&` を含みうる）と `Content-Type`、details の `url`・`final_url`・`cause`、呼び出し側の値を引用する検査の文、呼び出し側の名前を引用する mcptool の `unknown argument "…"`、`internal_error` の文（Go の誤りの文）である。
- 引数の誤りのコードが、上の表のとおりになる。未知の名前・型の誤りの文言は上の 3 のとおりになる。
- 誤りが重なった呼び出しで、最初に返す誤りが変わりうる（未知 → 必須 → 型の順）。
- 説明書（`usage.md`）の回復の表を、上のコードで書き直す。
- `tools/list`（annotations を含む）と instructions は変わらない。

これらの変化は 1 つのコミットにまとめる。どれも殻を mcptool に替えたことから生じ、ほかと切り離しては得られない。

## 見つけた不具合（移行で閉じる。別のコミットで直したものは、そう書く）

- 呼び出し側の誤りでも取得の誤りでもない失敗が、MCP でも CLI でも `invalid_argument` で返り、正しい引数を直せと読ませていた。`internal_error` にした（上の 3）。
- CLI の誤りの 1 行（stderr）が `json.Marshal` で書かれ、`<`・`>`・`&` を逃がしていた。リポの決まり（JSON はどちらの面でも逃がさない）に反する。MCP の答えと同じく逃がさずに書くようにした（値は同じ）。
- MCP サーバの診断（読めない標準入力、壊れた要求）が、`mcp` サブコマンドに渡した stderr ではなく、プロセスの stderr に出ていた。`Server.Log` で受け取り、サブコマンドの stderr に出すようにした（`fix(mcp)` のコミット）。

## Consequences

- `internal/mcp` には、ツールの表を受け取る薄い組み立て（`New`・`Handler`・`Build`・`toolError`）と、説明書だけが残る。`internal/toolerr` は、コードの一覧と読み出しだけになる。
- 作法の不具合は mcptool の 1 回の修正で直り、下限を上げれば届く。

## Alternatives considered

| 案 | 採らない理由 |
|---|---|
| いまの殻を残し、中で mcptool を呼ぶ | 写しが残る。ADR-031 §6 の検査（`ToolServer` を mcptool の外で作らない）も通らない |
| annotations をやめる | `tools/list` から消え、ヒントで振る舞いを変えるクライアントには、読むだけのツールと分からなくなる（利用者の判断で、mcptool が素通しする） |
| エンジンのコードも `invalid_arguments` にする | CLI の誤りの JSON が変わる。兄弟の cve-lookup などと同じく、CLI のコードは変えず MCP の層で読み替える |

## References

- 組織 ADR-031、ADR-030、ADR-021 §4
- nlink-jp/mcptool v0.1.6: `docs/ja/migration.ja.md`、`docs/ja/design.ja.md` §2.2・§5.1
- ADR-0002、ADR-0004、brave-search の ADR-0003
- issue nlink-jp/web-fetch#2
