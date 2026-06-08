## Context

Job Assassin has no end-user documentation. Contributors rely on reading source code to understand installation, configuration, and usage. This design covers the structure and conventions for the documentation files being introduced.

## Goals / Non-Goals

**Goals:**
- Define which documentation files exist and what each must cover
- Establish a directory layout for `docs/` that scales as capabilities grow
- Set a convention so future code changes include documentation updates

**Non-Goals:**
- Documenting internal developer/contributor workflows (that belongs in `AGENTS.md` or a separate `CONTRIBUTING.md`)
- Auto-generating docs from code (godoc, OpenAPI, etc.)
- Internationalization of documentation

## Decisions

**`README.md` as the entry point**
`README.md` is the universally expected entry point for a GitHub-hosted project. It covers: what the project does, installation, quick-start, and links to detailed docs. Alternatives (a `docs/index.md` only, or a GitHub wiki) are less discoverable.

**`docs/` subdirectory for detailed content**
Detailed per-capability guides live under `docs/` as individual Markdown files (e.g., `docs/application-tracking.md`). This keeps the root `README.md` concise while allowing depth where needed. A flat structure (all docs in root) would clutter the repo; a deeply nested structure is unnecessary at this scale.

**Filename convention matches capability names**
Doc files under `docs/` use the same kebab-case names as the corresponding capability specs (`docs/application-lifecycle.md`, `docs/web-ui.md`, etc.). This creates a predictable 1:1 mapping between specs and user-facing docs.

**No tooling enforcement initially**
Documentation currency is enforced by convention (code review, `AGENTS.md` instruction) rather than CI tooling for now. Adding a lint step (e.g., checking that `docs/` files exist for each capability) is deferred until the initial docs are in place.

## Risks / Trade-offs

- **Docs drift over time** → Mitigated by `AGENTS.md` rule requiring doc updates alongside feature changes; reviewers are responsible for catching gaps.
- **Capability coverage is incomplete at first** → Acceptable; `README.md` and a subset of `docs/` pages are better than nothing. Coverage expands incrementally.
