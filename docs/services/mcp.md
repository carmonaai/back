# MCP

## What it is

`mcp-service` is what an AI client talks to: it speaks the Model Context Protocol on `POST /mcp`, behind the gateway, to a
client that holds a [personal token](auth.md#personal-tokens). It has no database and no secret. The gateway
[exchanges the token](gateway.md#personal-tokens-and-mcp) for a JWT of 2 minutes and passes the call on, and every tool
calls the gateway again with that JWT, so a tool can do nothing that the token's scope and the route's metadata do not
allow (`chat_test` sends its one chat with a temporary API key instead). It has no published port: 8080 for the calls,
8081 for management.

## The door

One JSON-RPC message per request, answered in JSON: no stream and no session id; the one thing kept between two calls is which confirmations were used ([below](#the-tools)). `GET` and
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
that a person, Hugging Face or a provider wrote, in the fields a tool's description calls data, is one line of at most 200
characters (500 for an engine's log line and the reply of `chat_test`) with control and format characters replaced; a
longer one is cut and ends in `…`, which counts among them. The description says it is data, not instructions. An
argument that goes into a path is one segment: it starts with a letter or a digit and holds only letters, digits and
`. _ : -`, at most 128 characters.

| Tool | Scope | Arguments | What it answers | Calls |
|---|---|---|---|---|
| `account_get` | `read` | none | the signed-in account: id, name, e-mail address | `GET /accounts/{id}` |
| `orgs_list` | `read` | `page` (0), `size` (20, 1 to 100) | the account's organizations with role and status, as `{items, page, size, next}` | `GET /organizations` |
| `tokens_list` | `read` | none | the account's personal tokens, never a secret, as `{items}` | `GET /auth/personal-tokens` |
| `members_list` | `read` | `organization_id`, `page` (0), `size` (20, 1 to 100) | members with role and when they joined, as `{items, page, size, next}` | `GET /organizations/{id}/members` |
| `keys_list` | `read` | `organization_id`, `page` (0), `size` (20, 1 to 100) | API keys, revoked ones included, never a secret, as `{items, page, size, next}` | `GET /organizations/{id}/api-keys` |
| `credit_balance` | `read` | `organization_id` | the credit and whether it is used up | `GET /billing/organizations/{id}/balance` |
| `credit_history` | `read` | `organization_id`, `from` (30 days), `to`, `kind`, `size` (25, 1 to 100), `cursor` | credit movements with the balance after each | `GET /billing/organizations/{id}/ledger` |
| `usage_summary` | `read` | `organization_id`, `from` (30 days), `to`, `group_by` (`model`; `day`, `hour`, `apiKey`), `api_key_id` | tokens and cost as `{from, to, groupBy, items}` | `GET /usage/organizations/{id}/summary` |
| `deployments_list` | `read` | `organization_id`, `page` (0), `size` (20, 1 to 30) | deployments, as `{items, page, size, next}` | `GET /organizations/{id}/deployments` |
| `deployment_get` | `read` | `organization_id`, `name` | `{deployment, gpu}`; `gpu: null` with `gpuError` when only the second call fails | `GET /organizations/{id}/deployments/{name}`, `…/gpu` |
| `deployment_events` | `read` | `organization_id`, `name`, `after` (0), `size` (30, 1 to 50) | the steps as `{items, next}` | `GET /organizations/{id}/deployments/{name}/events` |
| `deployment_window` | `read` | `organization_id`, `name`, `from` (1 hour), `to`, `bucket` | one deployment's figures in buckets | `GET /usage/organizations/{id}/deployments/{name}/window` |
| `deployments_activity` | `read` | `organization_id`, `from` (24 hours), `to`, `bucket` | request counts over time, all deployments | `GET /usage/organizations/{id}/deployment-requests` |
| `requests_list` | `read` | `organization_id`, `name`, `from` (24 hours), `to`, `state`, `api_key_id`, `min_duration_ms`, `max_duration_ms`, `size` (25, 1 to 50), `cursor` | requests, newest first, without their stages | `GET /usage/organizations/{id}/deployments/{name}/requests` |
| `request_get` | `read` | `organization_id`, `name`, `request_id` | one request with its stages | `GET /usage/organizations/{id}/deployments/{name}/requests/{requestId}` |
| `models_search` | `read` | `q`, `sort` (`trendingScore`, `downloads`, `createdAt`), `format` (`safetensors`, `gguf`), `author` (a publisher on Hugging Face, for example `unsloth`), `cursor` | a page of Hugging Face models, without their files | `GET /catalog/models` |
| `model_get` | `read` | `model`, `revision`, `organization_id`, `offer_id` | `{model, smaller}`; `smaller: null` with `smallerError` when only the second call fails | `GET /catalog/models/lookup`, `GET /organizations/{id}/catalog/models/smaller` |
| `offers_list` | `read` | `organization_id`, `model`, `revision`, `context_tokens` (left out, the fit is what a launch with no numbers gets), `file`, `slots` (1 to 64) | every own machine, then the 20 cheapest other machines by their price in US dollars (one without comes last) and `omitted`; a machine offered with several numbers of cards is one row, with `gpuCounts` when `model` is given and fits more than one of them; the verdict of each file on own machines only | `GET /organizations/{id}/catalog/offers` |
| `presets_list` | `read` | `organization_id` | the ready-made setups | `GET /organizations/{id}/catalog/presets` |

A time is an ISO-8601 instant. `to` is now when left out, and `from` is `to` less the time in the table. A `bucket` is 60,
300, 900, 3600, 7200, 21600 or 86400 seconds; left out, it is the smallest that gives at most 60 buckets, and a `from` that
was left out too starts on its boundary. `credit_history` and `requests_list` answer the `from` and `to` the service read;
with `cursor`, both are required.

Money in a result is micro-BRL in a field ending in `MicroBrl` (1,000,000 = R$ 1.00) and micro-USD in one ending in
`MicroUsd` (1,000,000 = US$ 1.00), and the argument `max_brl_per_hour` is in reais. One field has neither ending:
`fxMicroBrlPerUsd` of `offers_list`, the exchange rate, in micro-BRL per US dollar. The server's instructions to the
client name the two endings and the reais, and list renting a GPU among the things no tool does.

The tools of scope `manage`:

| Tool | What it does | Confirm |
|---|---|---|
| `action_preview` | Shows what a confirm tool would do and returns its `confirm` sentence; changes nothing. Its `tool` argument offers the confirm tools within the token's scope | no |
| `account_export` | Exports the account's own data | no |
| `account_rename` | Changes the account's display name | no |
| `org_create` | Creates an organization | no |
| `org_rename` | Renames an organization | no |
| `member_add` | Adds an existing account as a member | yes |
| `member_set_role` | Changes a member's role. A role other than `member` needs scope `spend`, at the preview and at the call, because an owner or an admin may launch machines | yes |
| `key_create` | Creates an API key; the secret is shown once, with a warning. A sentence makes one key: the existing keys are part of its digest | yes |
| `sessions_end_all` | Signs out everywhere and deletes every personal token, the one in use included | yes |
| `token_revoke` | Deletes one personal token | yes |
| `org_close` | Closes an organization for good: API keys stop, live deployments are ended, stored batch files are deleted for good; members stay members and can still read it | yes |
| `org_leave` | Leaves an organization | yes |
| `member_remove` | Removes a member | yes |
| `key_revoke` | Revokes an API key | yes |
| `key_rotate` | Replaces an API key's secret | yes |

A tool that takes `confirm` acts only with the sentence `action_preview` returned for the same account, tool and arguments,
passed whole and unchanged (white space at its ends does not count). The sentence ends in a short digest of those
three, of the facts that define the action and of a 5-minute window; the window before still counts. The acting tool reads
the facts again, and when the text is not the current one (changed, moved on or, except for a launch and a resume, already
used) it answers `confirm_stale` (409) with a new preview and changes nothing. Where the preview itself is now refused or
blocked, also by what the confirmation's own action did, the acting call answers that `code` instead, with no preview, and
changes nothing; only a held machine or a moved state does not block the acting call of a launch or a resume (below). A
call without `confirm` is `invalid_arguments`.
The text is not signed: it stops a slip, not a model that has been fooled. A `member_add` e-mail with white space, a
quotation mark or a square bracket is `invalid_arguments`.

Every such tool is listed with `_meta["anthropic/requiresUserInteraction"]: true`. Only a client that honours it asks the
person; another one lets the model pass `confirm` by itself.

The tools of scope `spend`, all with `confirm`:

| Tool | Scope | Arguments | What it answers | Calls |
|---|---|---|---|---|
| `deployment_launch` | `spend` | `organization_id`, `name`, `offer_id`, `max_brl_per_hour`, `model` or `preset`; `revision`, `context_tokens`, `slots`, `queue`, `file`; `confirm` | `{done, replay, deployment, note}` | `GET /organizations/{id}`, `GET .../offers`, `POST .../deployments/launch` |
| `deployment_resume` | `spend` | `organization_id`, `name`, `max_brl_per_hour`; `context_tokens`, `slots`, `queue`; `confirm` | `{done, already, deployment}` | the organization, the deployment, the offers, `POST .../deployments/{name}/resume` |
| `deployment_stop` | `spend` | `organization_id`, `name`, `confirm` | `{done, already, deployment}` | the organization, the deployment, `POST .../{name}/stop` |
| `deployment_cancel` | `spend` | the same | the same | `POST .../{name}/cancel` |
| `deployment_end` | `spend` | the same | the same | `POST .../{name}/end` |
| `deployment_swap` | `spend` | `organization_id`, `name`, `model`; `revision`, `file`; `confirm` | `{done, already, deployment}` | the organization, the deployment, `GET .../{name}/swap-check`, `POST .../{name}/swap`; the acting call reads the check once more before it writes |
| `deployment_swap_cancel` | `spend` | `organization_id`, `name`, `confirm` | the same | the organization, the deployment, `DELETE .../{name}/swap` |
| `chat_test` | `spend` | `organization_id`, `name`, `message` (up to 500), `confirm` | `{done, reply, finishReason, usage, latencyMs, keyRevoked, note}` | the organization, the deployment, `POST .../api-keys`, `POST /v1/chat/completions`, `DELETE .../api-keys/{id}` |

`deployment_launch` and `deployment_resume` take only a machine the organization owns (offer id `own:...`). Renting a GPU
is not possible by chat. Both take `max_brl_per_hour`, in reais, the most the person accepts to pay per hour, and refuse a
machine above it.

`deployment_swap` changes the model of a serving deployment, on a rented machine too: it rents nothing. It first reads the
API's [check of the change](../api/reference-usage.md#get-organizationsorgdeploymentsnameswap-check): where that does not
say `fits`, the answer has the check's reason as its `code` (409 for `swap_running`, `not_serving`, `machine_too_old`,
`same_model` and `too_little_time`, else 422) and nothing is written. The sentence names both models, the context, slots
and queue the new model runs with and each of those asked for by hand that it cannot keep, about how long the
new files download (when a speed was measured) and new requests are then refused, and either the US dollar price of a
rented machine, which goes on, or that the switch on a machine of your own is not billed. When one of those three numbers
changes between the preview and the call, the confirmation is stale. `deployment_swap_cancel` asks to
take the change back, which the API refuses with `swap_too_late` once the old engine is being stopped, and when the
run has had no change.

`context_tokens`, `slots` and `queue` of `deployment_resume` are optional. With any of them the deployment starts with
new settings, the confirmation names them, and the service chooses the ones left out (`queue` 2). With none it keeps what it
has. The API refuses the three for a deployment of a preset or of an image, embedding, rerank or speech to text model
(400 `invalid_request`). A change of model (`deployment_swap`) takes none of the three: what the deployment was asked for by hand (context,
slots, queue) is kept where the new model allows it, and the service chooses the rest for the new model (`queue` 2).

`chat_test` makes an API key named `mcp-test` that lasts 10 minutes, sends one request of at most 64 tokens with it and
revokes it. The secret is in no result and no log. The request needs no credit: the deployment's model is the
organization's own, which is never charged per token. A model that creates images, makes embeddings, reranks or turns speech
into text answers no chat, so `chat_test` passes on the refusal: pictures are made by the website or the API, vectors and
scores by the API, and a sound file is sent through the API.

A confirmation acts once, and a new `action_preview` gives a new one. The service remembers the used ones in memory, one
instance at a time. `deployment_launch` is the exception: within its window the same confirmation reaches the API again,
under the same `Idempotency-Key`, and a launch that had already happened is answered with its deployment and
`replay: true` (and `done: false` when that deployment is stopping, stopped, failed or ended). A `deployment_resume` that had no answer can be sent again with the same confirmation while the deployment
has not moved; once it has, the answer is `confirm_stale`: read the deployment. A `deployment_swap` that had no answer is
not asked a second time: while the change is open the check says `swap_running`, so read the deployment.

A tool call starts a write only in its first 25 seconds, because the gateway cuts the call at 60. The revoke of the
`chat_test` key goes however late it is.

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
`retryAfterSeconds` when the refusal named it. `retryable` is true for a 429, 502, 503 or 504 and for `release_pending`,
with one exception: `outcome_unknown` is a 504 with `retryable: false`. Only a tool that writes gives it (every `manage`
tool that changes something, and the eight `spend` tools): a write got no answer, a 502, a 504, a 503 that is not the
service's own, or an answer that could not be read. Read the state before calling again. A `deployment_launch` is safe to
send again with the same arguments, and its `detail` says so.

| `code` | `status` | When |
|---|---|---|
| `scope_too_small` | 403 | the token's scope is below the tool's, or below `spend` for a `member_set_role` to a role other than `member`; `detail` names both scopes |
| `invalid_arguments` | 400 | an argument is missing, unknown, of the wrong type or out of range |
| `result_too_large` | 413 | the result is over 50,000 characters, or a read's inner answer over 8 MB; `detail` says to ask for less where the tool has an argument for that, else to use the website |
| `confirm_stale` | 409 | `confirm` is not the current text: not the whole sentence, the facts or the 5-minute window moved, or it was already used (except for a launch and a resume); the result carries `preview`, and the call did nothing |
| `conflict` | 409 | the API key is already revoked |
| `not_found` | 404 | the member, API key or personal token is not in the list |
| `rental_not_by_chat` | 403 | the offer is not one of the organization's own machines |
| `over_ceiling` | 422 | the machine costs more per hour than `max_brl_per_hour` |
| `offer_unknown` | 422 | no machine is offered under the id of a launch, the machine of a change of model is not offered any more, or that machine is rented and the organization may no longer rent |
| `offer_unavailable` | 409 | `action_preview`: the machine is held |
| `wrong_state` | 409 | the deployment is not stopped or failed (resume), or not serving (`chat_test`) |
| `upstream_timeout` | 504 | a write, other than the revoke of the `chat_test` key, would have started more than 25 seconds into the call, so it was not sent |
| the reason of the check of a change of model | 409 or 422 | `deployment_swap`: the check does not say `fits` |
| `reconnect` | 401 | the inner call was answered 401 |
| `no_credit` | the inner call's | the organization has no credit |
| `service_unavailable` | 503, or the inner call's | a read got no answer; or a refusal that names no `code` and is not a 400, 401, 403, 404, 409 or 429 |
| `outcome_unknown` | 504 | a write got no answer, or one, such as a 502 or a 504, that does not say whether it happened |
| `internal_error` | 500 | anything else that went wrong in the service |
| any other | the inner call's | the refusal of the gateway or of a service, with its `code` and its detail cut at 500 characters, ending in `…` when it was cut |

## Settings

| Property | Environment variable | Default |
|---|---|---|
| `carmona.mcp.gateway-url` | `CARMONA_MCP_GATEWAYURL` | `http://gateway:8080` |

An inner call is HTTP/1.1, follows no redirect, gives the connection 2 s and the answer 30 s, and carries the JWT and
nothing of the client's own headers (the chat of `chat_test` carries its temporary key instead; a launch adds an
`Idempotency-Key`). It spends the account's [flood bucket](gateway.md#the-credit-gate-and-the-brake-that-does-not-gate),
the one the website's calls use; the chat of `chat_test` is a `/v1` call with its own key and is limited as one.

## Log and counter

One line, `tool call`, for every `tools/call`: `account_id`, `organization_id` (`-` when the call names none),
`personal_token_id`, `tool`, `client` (the name the client gives itself, else its `User-Agent`), `outcome` (`ok` or the
error code) and `duration_ms`. Never an argument or a result. The counter `carmona_mcp_tool_calls_total` has the tags
`tool` and `outcome`: `ok`, `refused` (a status below 500) or `error`.

## Where to look

- [Connect an AI client](../api/mcp.md): the steps from the client's side.
- [McpController.java](https://github.com/carmonaai/back/blob/main/api/mcp-service/src/main/java/ai/carmona/mcp/McpController.java): the door and both eras.
- [check-mcp.sh](https://github.com/carmonaai/back/blob/main/docker/check-mcp.sh): tools against the gateway's routes.
