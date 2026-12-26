# Connect an AI client

Carmona has an [MCP](https://modelcontextprotocol.io) server at `/mcp` on the gateway, so an AI client can read and
manage your account from a chat. The client signs in with a personal token of your account, and the token's scope
decides how much it may do.

Below, the gateway is the local stack's, `http://localhost:8080`; for another one, use its address.

## 1. Make a token

On the website, open **Minha conta**, then **Tokens pessoais**, then **Criar token**. Choose a name, what the token may
do and how many days it lasts (30 unless you change it, at most 365), and type your password. The token is shown once,
with the command of step 2 ready to copy.

Or call the API. Log in, then create the token, which asks for the password again:

```bash
G=http://localhost:8080
JWT=$(curl -s -X POST "$G/auth/login" -H 'Content-Type: application/json' \
  -d '{"email":"ada@example.com","password":"correct-horse-battery"}' | sed -nE 's/.*"token":"([^"]+)".*/\1/p')
curl -s -X POST "$G/auth/personal-tokens" -H "Authorization: Bearer $JWT" -H 'Content-Type: application/json' \
  -d '{"name":"claude-code","scope":"read","expiresInDays":30,"password":"correct-horse-battery"}'
```

The `token` in the answer starts with `cmn_pat_` and is never shown again. An account holds at most 10 tokens that have
not expired.

A token has one scope. Give it the lowest that does the job.

| Scope (on the website) | What the client may do |
|---|---|
| `read` (Só ler) | See the account, its personal tokens, organizations, members, API keys (never a secret), credit, usage, deployments with their events, figures and requests, the model catalog, GPU offers and presets. It changes nothing |
| `manage` (Administrar) | All of `read`, and: export the account's data and rename the account; create, rename, leave and close organizations; add and remove members and give a member the role `member`; create, rotate and revoke API keys; revoke personal tokens and sign out everywhere. The secret of a new or rotated key appears in the chat, once |
| `spend` (Gastar crédito) | All of `manage`, and: make a member an owner or an admin; launch and resume deployments on machines the organization already owns, stop, cancel and end deployments, change the model of one and cancel that change, and test one with a short chat |

## 2. Add it to Claude Code

```bash
claude mcp add --scope user --transport http carmona http://localhost:8080/mcp --header "Authorization: Bearer cmn_pat_..."
claude mcp list
```

`claude mcp list` checks it: `carmona` is in the list, with whether it answered. The first command contains the token, so
it can stay in your terminal history, and Claude Code keeps it on your computer.

Another client can use the same address and header if it speaks MCP over streamable HTTP and can send its own
`Authorization` header. A client that can only sign in with OAuth cannot connect yet.

## What the client asks you first

Eighteen tools add access, remove something or spend: adding a member, changing a role, creating a key, everything that
revokes, rotates, removes, leaves, closes or signs out, and every tool that `spend` adds. Each acts only with a confirmation sentence that a
read-only preview wrote, and is marked so that Claude Code asks you on every call, even when you allowed all tools. In a
run with nobody to ask, such as `claude -p`, Claude Code refuses these tools. A launch and a resume also carry the
highest price per hour that you accept.

A client that does not honour that mark lets the model confirm by itself. Give such a client a `read` token.

## Never by chat

No tool closes your account, changes your e-mail address or password, pays or adds credit, accepts terms, creates a
personal token, or takes a password or a Hugging Face token. Renting a GPU is not possible by chat either.

## End the access

- Revoke the token: on **Tokens pessoais**, or with `DELETE /auth/personal-tokens/{id}`. It stops at its next call.
- Let it expire: it lasts 30 days unless you chose otherwise, and never more than 365.
- Reset your password, or sign out everywhere: both delete every token of the account.

An API key that was created in a chat is not a personal token: it keeps working until you revoke it.

## When a call fails

A tool that did not work answers with a `code`, and a token that is wrong, revoked or expired is a 401 before any tool
runs: [the codes](../services/mcp.md#errors).
