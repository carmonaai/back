# Status: which note to trust

Notes written beside the code, and pages like these, can fall **behind the code**. That is normal for a fast-moving prototype, and this page says so plainly, because a reader who trusts a stale statement believes something false about the system.

Two rules settle every conflict:

1. **When a note and the code disagree, the code wins.**
2. **When two notes disagree, the one with the newer date wins**, and the code settles what remains.

## Why the rules exist

Three claims about this system were repeated from summaries instead of from the code, and all three were wrong:

- *"The gateway's flood brake is per-replica, in memory."* It is not. The bucket is one Lua round trip in Valkey, shared by every replica. The in-memory bucket is used only on the fail-open path, taken when Valkey is unreachable. See [the gateway](../services/gateway.md).
- *"There is no observability."* There is: recording rules, twenty-eight alert rules and three provisioned dashboards. What is missing is the alerting *destination*. See [observability](../operations/observability.md) and [known gaps](gaps.md).
- *"The customer money endpoints still need gateway routes."* They have them. See [the gateway](../services/gateway.md).

Each was true once and stopped being true when the code changed. That is the failure these rules prevent: a note that was accurate when written, read later as if it still were.

## The habit that avoids it

Before you repeat a claim from any note, open the file it describes. The repository is small enough that this costs a minute, and every page on this site was written that way. CI itself is the one description that cannot lag: read `.github/workflows/`, not a summary of it.
