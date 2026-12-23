# MCP

## What it is

`mcp-service` is what an AI client talks to: it speaks the Model Context Protocol on `POST /mcp`, behind the gateway, to a
client that holds a [personal token](auth.md#personal-tokens). It has no database and no secret. The gateway
[exchanges the token](gateway.md#personal-tokens-and-mcp) for a JWT of 2 minutes and passes the call on, and every tool
calls the gateway again with that JWT, so a tool can do nothing that the token's scope and the route's metadata do not
allow. It has no published port: 8080 for the calls, 8081 for management.

## The door

One JSON-RPC message per request, answered in JSON: no stream, no session id, nothing kept between two calls. `GET` and
`DELETE` are a 405 with `Allow: POST`. A notification (a message with no `id`) is a 202 with no body. A request without the
headers the gateway sets (`id-account`, `id-personal-token`, `mcp-scope` and `Authorization`) is a 401.

## The two protocol eras

One handler serves both, from one list of tools. A request is modern when it is `server/discover`, names a protocol version
in `_meta`, or sends `MCP-Protocol-Version: 2026-07-28`; `initialize` is always the older era's.

| | Modern | Older |
|---|---|---|
| Versions | `2026-07-28` | `2025-11-25`, `2025-06-18`, `2025-03-26` |
| Methods | `server/discover`, `tools/list`, `tools/call` | `initialize`, `ping`, `tools/list`, `tools/call` |
| What a request must carry | the headers `MCP-Protocol-Version`, `Mcp-Method` and, on `tools/call`, `Mcp-Name`, equal to the body; the protocol version and the client capabilities in `_meta` | a `MCP-Protocol-Version` header, if sent, names one of the three (`initialize` excepted) |
| What a result adds | `resultType`, the server's name in `_meta`; on `server/discover` and `tools/list` a `ttlMs` of 300,000 and `cacheScope: private` | nothing |
| An unknown method | 404 | 200 |

`initialize` answers the version the client asks for when it is one of the three, else `2025-11-25`. No protocol library is
in the production code; the MCP Java SDK's clients of both eras are test dependencies that drive the handler.

## The tools

`tools/list` shows only the tools within the token's scope (`read`, then `manage`, then `spend`, each including the ones
before). Every tool states the four annotations, and answers `structuredContent` with the same JSON as a text block. Text
that a person wrote, a name for one, is one line of at most 200 characters with control and format characters replaced, and
the tool's description says it is data, not instructions. An argument that goes into a path is one segment: it starts with a
letter or a digit and holds only letters, digits and `. _ : -`, at most 128 characters.

| Tool | Scope | Arguments | What it answers | Calls |
|---|---|---|---|---|
| `account_get` | `read` | none | the signed-in account: id, name, e-mail address | `GET /accounts/{id}` |
| `orgs_list` | `read` | `page` (0), `size` (20, 1 to 100) | the account's organizations with role and status, as `{items, page, size, next}` | `GET /organizations` |

`docker/check-mcp.sh` compares the calls of the tools with what the gateway's routes allow a personal token, so a tool
that needs a route the gateway keeps closed fails in CI ([Scripts](../operations/scripts.md#scripts)).

## Errors

A message the protocol cannot accept is a JSON-RPC error:

| HTTP | Code | When |
|---|---|---|
| 400 | -32700 | the body is empty or not JSON |
| 400 | -32600 | not a JSON-RPC 2.0 request; in the older era, an unsupported `MCP-Protocol-Version` |
| 400 | -32602 | modern: `_meta` lacks the protocol version or the client capabilities |
| 400 | -32020 | modern: the headers do not match the body |
| 400 | -32022 | modern: another version; `data` names `supported` and `requested` |
| 404 or 200 | -32601 | unknown method (modern, older) |
| 200 | -32602 | unknown tool, or `arguments` is not an object |

A tool call that did not work is a result with `isError: true` whose JSON is `{code, status, detail, retryable}`, with
`retryAfterSeconds` when the refusal named it. `retryable` is true for a 429, 502, 503 or 504 and for `release_pending`.

| `code` | `status` | When |
|---|---|---|
| `scope_too_small` | 403 | the token's scope is below the tool's |
| `invalid_arguments` | 400 | an argument is missing, unknown, of the wrong type or out of range |
| `result_too_large` | 413 | the result is over 50,000 characters |
| `reconnect` | 401 | the inner call was answered 401 |
| `no_credit` | the inner call's | the organization has no credit |
| `service_unavailable` | 503 | a read got no answer |
| `outcome_unknown` | 504 | a write got no answer, or one, such as a 502 or a 504, that does not say whether it happened |
| `internal_error` | 500 | anything else that went wrong in the service |
| any other | the inner call's | the refusal of the gateway or of a service, with its `code` and its detail cut at 500 characters |

## Settings

| Property | Environment variable | Default |
|---|---|---|
| `carmona.mcp.gateway-url` | `CARMONA_MCP_GATEWAYURL` | `http://gateway:8080` |

An inner call is HTTP/1.1, follows no redirect, gives the connection 2 s and the answer 30 s, and carries the JWT and
nothing of the client's own headers. It spends the account's [flood bucket](gateway.md#the-credit-gate-and-the-brake-that-does-not-gate),
the one the website's calls use.

## Log and counter

One line, `tool call`, for every `tools/call`: `account_id`, `organization_id` (`-` when the call names none),
`personal_token_id`, `tool`, `client` (the name the client gives itself, else its `User-Agent`), `outcome` (`ok` or the
error code) and `duration_ms`. Never an argument or a result. The counter `carmona_mcp_tool_calls_total` has the tags
`tool` and `outcome`: `ok`, `refused` (a status below 500) or `error`.

## Where to look

- [Connect an AI client](../api/mcp.md): the steps from the client's side.
- [McpController.java](https://github.com/carmonaai/back/blob/main/api/mcp-service/src/main/java/ai/carmona/mcp/McpController.java): the door and both eras.
- [check-mcp.sh](https://github.com/carmonaai/back/blob/main/docker/check-mcp.sh): tools against the gateway's routes.
