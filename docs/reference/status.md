# Status: which note to trust

This project keeps working notes beside the code, and some of them are **behind the code**. That is normal for a fast-moving prototype, and this page says so plainly, because a reader who trusts the wrong note believes something false about the system.

Two rules settle every conflict:

1. **When a note and the code disagree, the code wins.**
2. **When two notes disagree, the one with the newer dated block wins**, and the code settles what remains.

## What each kind of note holds

| Note | What it holds |
|---|---|
| The plan for the inference path | The plan itself, with a block at the top, newest first, that records every change and each deliberate deviation. |
| The observability note | The service level goals, the metric contract, the dashboards and the alerts. The [alerts page](../operations/alerts.md) is the current reading of the rules. |
| The phase logs | One working log per phase: the checklist, the decisions to keep consistent, and what was found on the way. |
| The service template | The template for a new service and its list of pitfalls. [Add a service](../operations/add-a-service.md) is the current how-to. |
| `.github/workflows/` | What CI does. Read the workflow, not a description of it. |

## Which of them lag

| Note | State |
|---|---|
| The project's overview note | **Stale.** It still describes observability as "later" and says there is no refresh flow, and both exist. Read its status table as history. |
| The second planning review | **A snapshot, not a status.** It produced the ranked gaps. Its findings were the input to the work, and the plan's top block says what happened to each. |
| The hand-over written at the end of the first phase set | **Behind by one pass.** Its list of gaps still shows the fairness work and the instant 429 as open, and both were built later. |

## Why this page exists

Three claims were carried into early drafts of this site from summaries instead of from the code, and all three were wrong:

- *"The gateway's flood brake is per-replica, in memory."* It is not. The bucket is one Lua round trip in Valkey, shared by every replica. The in-memory bucket is used only on the fail-open path, taken when Valkey is unreachable. See [the gateway](../services/gateway.md).
- *"There is no observability."* There is: recording rules, twenty-four alert rules and three provisioned dashboards. What is missing is the alerting *destination*. See [observability](../operations/observability.md) and [known gaps](gaps.md).
- *"The customer money endpoints still need gateway routes."* They have them. See [the gateway](../services/gateway.md).

Each was true once and stopped being true when the code changed. That is the failure this page is meant to prevent: a note that was accurate when written, read later as if it still were.

## The habit that avoids it

Before you repeat a claim from any note, open the file it describes. The repository is small enough that this costs a minute, and every page on this site was written that way.
