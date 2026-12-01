---
name: carmona-docs
description: Rules for the public documentation site. Load before writing or changing a page under docs/, and when a code change alters a number, default, route, status code, alert or table that a page states.
---

# Carmona docs

The site is public and builds strictly. Everything not listed here is in `docs/internals/style-guide.md` (section "Rules of the documentation round") and `docs/internals/visual-spec.md`: read them, do not copy them.

## 1. Where a new fact goes

Pick the page kind first. One kind per page; if it needs two, split it.

- **Tutorial** (follow once, end with a check): `Start here`.
- **How-to** (one goal, steps in order): `Start here`, `Operations`.
- **Reference** (look up, fixed order, no story): `API`, `Reference`, and the tables in `Services`, `Data` and `Operations`.
- **Explanation** (why, alternatives, ceiling): `Architecture`, `The path of a request`, `Inference`, `Data`, `Services`.

Open the section's `index.md` and the neighbouring pages in `mkdocs.yml` before choosing. Extend the page that already holds the topic; a new page only when no page does.

## 2. Writing it

1. Open the code line first. No number, name, default, status code or path comes from a note, a log or another page. If code and page disagree, the code wins and the page changes.
2. Link to the page that owns a fact; do not repeat it.
3. Never write on a page: a customer or company name, a business plan, a price or margin, the owner's name or tasks, what a paid benchmark cost, hardware somebody rents or owns, a machine path, a session or agent name, a round or task id an outsider cannot read, usage numbers, the value of an environment variable, a secret or token. Variable names are fine.
4. A page over about 3,000 words is split, with a link from the first page.
5. Put a new page in the `nav:` of `mkdocs.yml` in the same change.

## 3. A decision

- A large decision with a date and a reason: a new file `docs/decisions/NNNN-short-title.md`, next free number, in the format of the existing ones (front matter `status` and `date`, then context, considered options, decision outcome with consequences, more information). Add a row to the table in `docs/decisions/index.md` and an entry to the nav.
- Every decision, large or small, also gets a row in the decision log (`docs/reference/decisions.md` and its sub-pages), with its reason. A decision with a thin record is only a row.
- A reversed decision gets a new record; the old one is not edited, only marked superseded with a line naming the new one.

## 4. A landed change

Add an entry at the top of `docs/changelog.md`: dated by the commit on `main`, one short paragraph, linking the pages and records it touched. Then update every page that states a changed number, default, route, status code, alert or table. Grep `docs/` for the old value.

## 5. Before committing

- `mkdocs build --strict` (the command the docs workflow in `.github/workflows/docs.yaml` runs). Zero warnings; a broken link, anchor or missing nav page fails it.
- `bash docker/check-docs.sh`.
- Commit only the files you changed.
