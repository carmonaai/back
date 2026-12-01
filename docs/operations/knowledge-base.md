# Knowledge base

The repository carries working notes for the people, and the coding agents, who change it. They sit in `.claude/skills/`, one
folder per topic, and each starts with a short description that says when to read it. They are not product documentation and
not a specification. This site is the documentation. This page says what the notes are, and which side wins when a note and the
code disagree.

## What the notes hold

| Skill folder | Holds | Read it when |
|---|---|---|
| `carmona` | product, repository map, what is built and what is planned, pending decisions | you start anything in the workspace |
| `carmona-architecture` | the architecture rules (module split, layering, hardening, data-protection rules) and the inference plan with its references | you design, review or change a service |
| `carmona-new-service` | how to scaffold a `<name>` and `<name>-service` pair, with templates and a list of pitfalls | you create or restructure a service |
| `batch-inference-design` | a distilled system design of batch inference, with a note on what carries over to a real engine | you design or review the inference path |
| `carmona-handson` | an index of reference course pages, fetched only on demand | you want the course material behind a pattern |

Each folder has a `SKILL.md` with a front matter (`name`, `description`) and often a `references/` folder of longer files. The
description is what decides whether an agent loads the skill, so it says when to use it and not what it contains.

The task of adding a service has a page here too: [Add a service](add-a-service.md) is the list of what to touch, and
`carmona-new-service` holds the templates behind it.

## The code wins

The rule is one sentence: **when a note and the repository disagree, the repository wins.**

That is not a formality. A note is written at the end of a phase and is not edited when a later phase changes what it
describes. So a status table can still say that observability and CI are "later" while `ci.yaml` runs and the Prometheus and
Grafana folders exist, and a repository map can say that `docker/` has no compose file while `docker/compose.yaml` runs 17
services. Use the notes to find the why and the history, a decision, a rejected alternative, a pitfall that cost a day. Use
the repository, or the pages of this site that were checked against it, for the what.

The same goes for the open questions. The notes keep their own list of pending decisions, and some of its entries are answered by the code
today. [Known gaps](../reference/gaps.md) is the list this site keeps up to date, and [Decisions](../decisions/index.md) records
the ones that were made.

## Why it is like this

**Notes in the repository, not in a wiki.** They are versioned with the code, visible in a pull request that changes a
decision, and readable by an agent that has only cloned the repository.

**Skills rather than documents.** The description in the front matter is a load trigger, so the knowledge arrives when it is
relevant instead of being read once and forgotten. That is why the files are written as instructions rather than as prose.

**Snapshots, not live pages.** A note that is edited to stay current loses the history the notes exist to keep. The price is that
a reader has to know the date of a note, which is why this site, and not the notes, is the place for what is true today.

## What would change it

- **Hosting.** The repository map and the status tables assume one laptop; they are rewritten together when the platform
  leaves it.
- **A check that finds a stale note.** Today only a reader notices that a note is behind.
