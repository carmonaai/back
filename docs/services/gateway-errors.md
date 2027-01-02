# Gateway errors and the access log

Every error body the gateway writes, the status and `Retry-After` of each, and the one log line it keeps for every request. This page is a reference. How the gateway decides to refuse is on the [Gateway](gateway.md) page. The same codes as a client sees them, with the codes of inference-service, are in [The Carmona API](../api/index.md#errors).

## The error contract

`OpenAiErrors` is the only thing that writes an error body. Every response is
`{"error":{"message","type","param","code"}}` with `param` always null, and every message is a fixed string:
nothing from the request is echoed, and `e.getMessage()` is never used.

| Status | `type` | `code` | When | Retry |
|---|---|---|---|---|
| 400 | `invalid_request_error` | `unsupported_framing`, `credentials_in_url` | bad framing, or a credential in the URL | — |
| 401 | `invalid_request_error` | `invalid_api_key` | `/v1`: missing, malformed, unknown, revoked or expired key | — |
| 401 | `invalid_request_error` | `invalid_token` | console routes: no token, or a token that does not verify (with `WWW-Authenticate: Bearer`) | — |
| 401 | `invalid_request_error` | `invalid_token` | `/mcp`: no personal token, or one that is wrong, revoked or expired (with `WWW-Authenticate: Bearer`) | — |
| 402 | `insufficient_quota` | `insufficient_balance` | the organization's prepaid balance is used up, on a `/v1` path other than chat, pictures, vectors, reranking, transcription and models (there inference-service answers it, for a public model) | — |
| 403 | `permission_error` | `organization_not_active` | the key is fine, the organization is not | — |
| 403 | `permission_error` | `forbidden_origin` | a browser `POST` to a cookie endpoint, or any browser call to `/mcp`, from an origin that is not a console origin | — |
| 403 | `permission_error` | `not_for_personal_tokens` | the scope of a personal token does not allow the call | — |
| 403 | `permission_error` | `registration_closed` | `POST /auth/register` while registration is closed | — |
| 404 | `invalid_request_error` | `not_found` | no route, or batch hidden | — |
| 408 | `invalid_request_error` | `request_timeout` | the body did not arrive in time (the connection is closed) | — |
| 411 | `invalid_request_error` | `length_required` | a `POST` to `/v1` without `Content-Length` | — |
| 413 | `invalid_request_error` | `request_too_large` | body over its cap: 4 MB on `/v1/`, 32 MB for a chat completion, a fixed 26,000,000 bytes for `POST /v1/audio/transcriptions`, a fixed 32 KiB for `/v1/images/generations`; 1 MB on every other route | — |
| 429 | `rate_limit_exceeded` | `rate_limit_exceeded` | the caller's flood-brake bucket is empty | `Retry-After` and `Retry-After-Ms` from the refill, at least 1 |
| 429 | `rate_limit_error` | `gateway_busy` | a route holds its `max-concurrent` calls, or the organization holds its `organization-share` of them or is over its `upload-share` on that route | `Retry-After: 1`, `Retry-After-Ms: 1000` |
| 503 | `api_error` | `service_unavailable` | the key lookup, the JWKS, the credit check or the personal token exchange is unavailable; or an upstream with no breaker is unreachable | `Retry-After: 5` for the lookup, 30 for a route |
| 503 | `api_error` | `inference_unavailable`, `batch_unavailable` | the route's breaker is open, or the connection to the upstream was refused, timed out or closed early | `Retry-After: 30` |
| 503 | `api_error` | `server_draining` | this replica is restarting | `Retry-After: 1`, and `Connection: close` |
| 504 | `api_error` | `upstream_timeout` | the route's `response-timeout`, or a 504 from the upstream | — |

`OpenAiErrors.retryHeaders` puts both `Retry-After` (seconds) and `Retry-After-Ms` on every 429 and 503 the
gateway writes, whoever chose the status: the milliseconds are the seconds times 1,000 unless the writer set them,
because SDKs honour the millisecond header when it is there. An answer an upstream wrote passes through with its own
headers. A 405, 406, 415 and the like get one fixed message each; an unlisted 4xx is a plain `invalid_request` and an
unlisted 5xx a plain `internal_error`.

`RouteBulkheadFilter` copies the route's `fallback-code` into an exchange attribute, because
`UpstreamFailureHandler` runs outside the filter chain and gets the original exchange, not the route. That handler
exists because the two `/v1` routes have a circuit breaker and no fallback route (a fallback route would make the
gateway cache the whole request body in memory). An open breaker, a refused or hung connect and an upstream that
did not answer in time therefore reach it as errors, and it writes the 503 with `Retry-After: 30` and the route's
code, or the 504 `upstream_timeout` for a timeout. A failed connect counts as a breaker failure. A route with no
breaker gets the generic `service_unavailable` 503 from it for an unreachable upstream.

## The refusals of a rented launch

These are not the gateway's: deployment-service writes them in its own problem body, and the gateway passes them through. The other refusals of the deployment calls are in the [API reference](../api/reference-usage.md#errors-of-the-deployment-calls). Each has one fixed English message, as every refusal of the API has; the website writes its own sentence from the `code`.

| Status | `code` | Message | When |
|---|---|---|---|
| 409 | `price_changed` | the machine costs more per hour than the price that was sent, nothing was rented | a launch or a resume whose `maxPricePerHourMicroUsd` is below the price of the rented machine; the body also has that price, `pricePerHourMicroUsd` |
| 422 | `rental_token_refused` | a rented machine takes no Hugging Face token | a launch on a rented machine with a Hugging Face token, or of a gated model |
| 422 | `rental_requirements` | the machine does not meet the requirements for renting (memory, disk, driver, number of cards or price) | more than one card for `basalt` or `llamacpp` on a rented machine, a disk too small for the model, or a driver that [does not start vLLM's image](../operations/rented-machines.md#what-can-be-offered) |
| 422 | `rental_budget_short` | the spending limit for rented machines is used up, nothing was rented | the budget for rented machines does not hold this price for the time limit and the grace |

[`extend`](../api/reference-usage.md#post-organizationsorgdeploymentsnameextend) answers 409 `organization_not_active` when the organization is not active, `rental_budget_short` with the same text when the budget does not hold the added hours, and 503 `provider_unavailable` ("the provider did not confirm the new end, try again later") when the provider does not move the end of the pod.

## The access log

`AccessLogFilter` writes one JSON line per request — refusals included, because it wraps the security chain —
to its own file and nothing to stdout: logger `access`, `/var/log/carmona/access.log`, daily, gzipped,
`maxHistory` 184 days. Marco Civil da Internet art. 15 requires six months, and 184 days satisfies it. The
line carries `request_id`, `method`, `path` (no query string), `status`, `duration_ms`, `client_ip`,
`client_closed` when the caller hung up, and whichever ids the request had (`personal_token_id` for a call on `/mcp` and for a call made with the JWT a
personal token was exchanged for); `/actuator/**` is skipped. A caller
that hangs up before the answer starts is logged as 499. The `request_id` is the one on the request's record in
usage-service and on inference-service's own log lines for it (a failed request leaves a line there with the same
key), so one search finds all three.
