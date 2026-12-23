# Your first call

You will take a stack running on your own machine from nothing to a chat completion, then a streamed one, and then
find the request in the usage numbers. It takes about ten minutes and uses plain `curl`.

You need the stack up. [Run it on your machine](run-locally.md) gets you there, and `bash smoke.sh` passing
there tells you the pieces work. The commands below run in the `docker` folder of the repository, in a Bash shell,
and use the same compose files you started the stack with: if you started it with `-f` flags, repeat them after
`docker compose` in the command below. On Git Bash for Windows, put `MSYS_NO_PATHCONV=1` in front of it, or the
`@/run/secrets/...` argument is rewritten as a Windows path.

On the default stack the model engine is a simulator: it answers by echoing your prompt, so you see the whole path
a request takes, and the answer is not a real model's. The model is `carmona/qwen3-4b`, with a context window of
4,096 tokens and an output cap of 1,024.

```bash
G=http://localhost:8080
```

## 1. Make an account

Public sign-up is closed by default; the local stack opens it. Register, with a password of 8 to 128 characters and the current versions of the terms and the privacy notice (`placeholder-1` for both until the real texts exist):

```bash
curl -s -o /dev/null -w '%{http_code}\n' -X POST "$G/auth/register" \
  -H 'Content-Type: application/json' \
  -d '{"name":"Ada","email":"ada@example.com","password":"correct-horse-battery","termsVersion":"placeholder-1","privacyVersion":"placeholder-1"}'
```

`202`. The account exists but cannot log in until the email is verified. The local stack mails to Mailpit, whose
port is not published, so read the message from inside the network, through the `tools` container:

```bash
mailpit() { docker compose exec -T tools curl -s "http://mailpit:8025/api/v1/$1"; }
id=$(mailpit 'search?query=to:%22ada%40example.com%22' | grep -oE '"ID":"[^"]+"' | head -1 | cut -d'"' -f4)
vtoken=$(mailpit "message/$id" | grep -oE '/verify-email\?token=[A-Za-z0-9_-]+' | head -1 | sed 's/.*=//')
curl -s -o /dev/null -w '%{http_code}\n' -X POST "$G/accounts/verify-email" \
  -H 'Content-Type: application/json' -d "{\"token\":\"$vtoken\"}"
```

`204`. Now log in. The answer holds an access token, good for 15 minutes:

```bash
TOKEN=$(curl -s -X POST "$G/auth/login" -H 'Content-Type: application/json' \
  -d '{"email":"ada@example.com","password":"correct-horse-battery"}' | sed -nE 's/.*"token":"([^"]+)".*/\1/p')
```

## 2. Make an organization and give it credit

Everything you call belongs to an organization, and a new one has no credit. Create it:

```bash
ORG=$(curl -s -X POST "$G/organizations" -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"name":"First call"}' | sed -nE 's/.*"id":"([^"]+)".*/\1/p')
echo "$ORG"
```

Credit is added by the operator, through a route the gateway does not expose. Locally, you are the operator: the
`tools` container holds the stack's internal secret and calls the billing service directly. This grants R$10, which is
10,000,000 micro-BRL:

```bash
docker compose exec -T tools curl -s -H @/run/secrets/internal_token -H 'Content-Type: application/json' \
  -X POST http://billing:8080/billing/grants \
  -d "{\"organizationId\":\"$ORG\",\"amountMicroBrl\":10000000,\"reason\":\"first call\",\"idempotencyKey\":\"first-call-$ORG\"}"
```

The answer is the balance, with `amountMicroBrl` at 10000000. Without this step the chat call of
step 4 is a 402 `insufficient_balance`.

## 3. Get an API key

Only an owner or admin of the organization creates keys. You are the owner:

```bash
KEY=$(curl -s -X POST "$G/organizations/$ORG/api-keys" -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"name":"first call"}' | sed -nE 's/.*"key":"([^"]+)".*/\1/p')
```

The secret is in this answer and nowhere else; copy it somewhere if you want to keep it. A key starts with `cmn_test_` or `cmn_live_` and is 58 characters long (a 9-character prefix, 43 random characters and a 6-character checksum); the [overview](../api/index.md#api-key-for-v1) says how it is built. Check that the
gateway accepts it:

```bash
curl -s "$G/v1/models" -H "Authorization: Bearer $KEY"
```

You get the list with `carmona/qwen3-4b` in it. A `401 invalid_api_key` means the key was not copied whole.

## 4. A chat completion

```bash
curl -s -i "$G/v1/chat/completions" -H "Authorization: Bearer $KEY" \
  -H 'Content-Type: application/json' \
  -d '{"model":"carmona/qwen3-4b","messages":[{"role":"user","content":"Say hi."}],"max_tokens":8}'
```

The headers include `X-Request-Id`, a UUID the gateway made for this request. Keep it: you use it in step 6. The
body is OpenAI's chat completion: `choices[0].message.content` is the answer (here, the simulator echoing your prompt), and
`usage` holds `prompt_tokens`, `completion_tokens` and `total_tokens`, which is what you are billed on.

The same call works from an OpenAI SDK with the base URL set to `http://localhost:8080/v1` and the key as the API
key. The fields you may send are in the [reference](../api/reference.md#post-v1chatcompletions).

## 5. The same call, streamed

Add `"stream": true`. `-N` tells curl not to buffer, so you see the pieces as they come:

```bash
curl -sN "$G/v1/chat/completions" -H "Authorization: Bearer $KEY" \
  -H 'Content-Type: application/json' \
  -d '{"model":"carmona/qwen3-4b","messages":[{"role":"user","content":"Count to five."}],"max_tokens":16,"stream":true,"stream_options":{"include_usage":true}}'
```

Each line starting `data:` is a `chat.completion.chunk` with the next piece in `choices[0].delta`. Because you asked
for `include_usage`, every chunk carries `"usage": null` except the last one before the end, which has an empty
`choices` and the usage. The stream ends with `data: [DONE]`. Leave `stream_options` out and the usage chunk does not
come, although you are billed all the same.

## 6. Where the usage shows up

A finished request is reported to the usage service. Read what your organization used, grouped by model, over the
last hour (this form of `date` is GNU's; on macOS use `date -u -v-1H`):

```bash
FROM=$(date -u -d '-1 hour' +%Y-%m-%dT%H:%M:%SZ); TO=$(date -u -d '+1 hour' +%Y-%m-%dT%H:%M:%SZ)
curl -s "$G/usage/organizations/$ORG/summary?from=$FROM&to=$TO" -H "Authorization: Bearer $TOKEN"
```

You get one group, `carmona/qwen3-4b`, with the input and output tokens of the two calls. If the list is empty,
repeat the call in a few seconds: the report is sent after the request ends.

The balance moves later, because billing debits whole windows once they are sealed. This stack uses 10-second windows
and debits every 2 seconds, so a few seconds on:

```bash
curl -s "$G/billing/organizations/$ORG/balance" -H "Authorization: Bearer $TOKEN"
```

`amountMicroBrl` is now a little under 10,000,000. By default the window is 5 minutes plus a 60-second grace, and
billing debits every 60 seconds.

## What you did

You made an account, an organization and a key, called the model both ways, and read the result back. Two routes used
the API key and the rest the console token; the [overview](../api/index.md#who-is-calling-two-credentials) says
why. From here:

- The [reference](../api/reference.md) lists every route, its fields and its status codes.
- When a call fails, the [error codes](../api/index.md#errors) say what to do.
- If you got a 429, [rate limits](../api/index.md#rate-limits) says which limit you hit.
- If the stack does not start or the smoke test fails, [troubleshooting](../operations/troubleshooting.md) lists the causes by symptom.
