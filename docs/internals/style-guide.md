# How to write a page for the Carmona site

You are writing a page of a documentation site that explains a real production-shaped platform. Many people
and agents write pages, so this file is the shared contract: follow it and the pages read as one site.

Read [the fact sheet](fact-sheet.md) before you write. **Write from it.** If a page needs a fact it does not contain, open
the source file and read it — never invent a number, a class name, an endpoint or a behaviour.

---

## The reader

A competent engineer who has never seen this repository: a new colleague, a reviewer, a customer's architect.
They know what HTTP, Postgres and a JWT are. They do not know Carmona's decisions. Write for someone who will
ask "why is it like that?" after every sentence they read.

## Voice

- **Plain and concrete.** Short sentences. "The gateway strips it, then sets its own." Not "leveraging a
  header-sanitisation strategy".
- **Explain the why, always.** A page that only lists what the code does is a worse `git log`. Every mechanism
  earns a sentence on the problem it solves and, where it exists, the alternative that was rejected.
- **Honest about limits.** If something is a prototype shortcut, or a gap, say so in the same voice as the rest.
  This project's credibility rests on not overselling; a page that hides a ceiling is off-brand.
- **No marketing.** No "seamless", "powerful", "cutting-edge", "blazing fast", "robust solution". Numbers
  instead: "the first token must arrive within 30 s", with the code line read.
- Second person for the reader ("you send"), first person plural only for the project ("we chose"). Never
  "one might consider".

## Every page has this shape

1. **`## What it is`** — two or three sentences, the plainest possible statement of the thing's job. No
   history, no preamble.
2. **The mechanism**, in `##` sections that follow the reader's questions, not the file layout.
3. **`## Why it is like this`** — the decisions and the rejected alternatives, with the alternative named.
4. **`## What would change it`** — the ceiling and the upgrade path, from the fact sheet's shortcuts table.
5. **`## Where to look`** — a short list of the two to five files that matter, as repo-relative paths, each
   with a six-word reason. Link them: `[ChatHandler.java](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/ChatHandler.java)`.

Not every page needs all five headings verbatim, but the *information* must be there. A page of 120–220 lines
of Markdown is the target: dense, not padded.

## Visuals — the part that must be beautiful

Each page carries **exactly one hero diagram** plus, where it genuinely helps, one supporting Mermaid diagram.
The hero is hand-authored inline SVG using the shared classes — read [the visual spec](visual-spec.md) and copy an example
from it. The rules that matter most:

- The hero diagram is an **animated flow**: it shows how a request or data moves, not a static org chart.
- It must be legible in **both light and dark** themes without hardcoding colours — use the shared classes and
  `var(--…)` tokens only.
- Every node label is short (1–4 words). Detail belongs in the prose, not inside a box.
- The diagram must state its entry point and its direction so a reader knows where to start.

Mermaid is for **sequence and state**, and must be themed for dark mode: start the block with the init line
shown in the visual spec. Do not fight Mermaid's layout — if a diagram needs precise placement, make it SVG.

## Code references

- Name real classes, endpoints and config keys, exactly as they are spelled in the code.
- Link to files rather than quoting long excerpts. When quoting, quote fewer than 15 lines and only when the
  reader must see the exact shape.
- Endpoints: show the method and path (`POST /v1/chat/completions`).
- Numbers carry units and, where it matters, the conditions they were measured under ("the default is 30 s; a model can set its own"). A measurement names its conditions ("on one consumer GPU"),
  never the machine.

## Linking

Relative links between pages, with the `.md` ending: `[Admission](../requests/admission.md)`. MkDocs
resolves these; a broken one fails `--strict`, which is how the site
is verified. Link to source files on GitHub with an absolute URL, as above.

## Do not

- Do not invent a diagram of a mechanism you have not read the code for.
- Do not restate the fact sheet wholesale; use the parts your page needs.
- Do not add, rename or remove a page without putting it in the nav in the same change (`mkdocs.yml`). The
  strict build refuses a page that is in neither the nav nor `not_in_nav`.
- Do not add a dependency, a plugin, or a font from a CDN.
- Do not use emoji as section markers or bullet points.
- Do not write "TODO", "coming soon", or a placeholder of any kind. If something is unbuilt, state it as a gap.

---

## Rules of the documentation round

These rules came out of the audit of this site. They bind every page, and where they differ from the page shape
above (which is the shape of an explanation page), they win.

**One kind per page.** Each page is a tutorial, a how-to, a reference or an explanation. If a page needs two,
split it.

- **Tutorial.** You follow it from the top, once, and you end with something that works. Numbered steps, no
  choices. Tell: it starts "you will" and ends with a check.
- **How-to.** One goal, for a reader who knows the basics. Steps in order, each pitfall beside its step. Tell:
  the title is a verb and there is no theory.
- **Reference.** Something to look up: routes, settings, metrics, alerts, in a fixed order, with no story.
  Tell: you read one row and leave.
- **Explanation.** Why it is built this way: the mechanism, the alternatives, the ceiling. Tell: it answers "why".

**A decision record is one file** in `docs/decisions/`, named `NNNN-short-title.md`, in the format of the
existing ones: a front matter with `status` and `date`, then context, considered options, decision outcome with
its consequences, and more information. It goes into the table in `docs/decisions/index.md` and into the nav. A
decision without its date and its reason stays a row in the decision log.

**No number, name, default, status code or path without its code line read.** Open the file, read the line,
write the value. A figure from a note, a log or another page is not a source. When the code and a note
disagree, the code wins.

**The site is public.** Never write: a customer or company name, the business plan, a price or a margin, the
name or the tasks of the owner, what a paid benchmark cost, hardware somebody rents or owns, a machine path, the
name of a session or an agent, a round or task id that means nothing to an outside reader, usage numbers, the
value of an environment variable, a secret or a token. Environment variable names are fine.

**A page over about 3,000 words is split**, along the reader's questions, with a link from the first page to
the others. **A new page goes into the nav in the same change**, where a reader would look for it.
