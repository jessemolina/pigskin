# Graduation criteria — pigskin-local → dot-claude upstream

When a rule in `.claude/rules/web/tanstack/*.md` has earned an
upstream PR against `mentaurolabs/dot-claude/rules/web/stacks/tanstack/`.

## Universal criteria (all rules)

A rule graduates when ALL of the following are true:

1. **Two-phase survival** — the rule has held its shape through at
   least two pigskin phases (see
   `.claude/memory/plans/frontend-e2e-tanstack.md`) without material
   revision. A revision on the same day it was written doesn't reset
   the clock, but a rewrite two phases in does.
2. **Second-workspace reapplication** — the rule has been applied
   cleanly in at least one workspace outside pigskin. This can be:
   - Another `web-*` repo in the org
   - A scratch/spike project used to test the pattern
   - A documented review against a peer's frontend where the rule
     would fit unchanged
3. **Zero coupling to pigskin-specific facts** — the graduated version
   drops file:line citations to pigskin, replacing them with generic
   examples. Anything that reads as "in pigskin, we…" cannot ship
   upstream.

Failing any of these, the rule stays local. Failing #2 in particular
means the rule is a pigskin idiosyncrasy, not a pattern — no matter
how well it works here.

## Per-rule status (Phase 0)

| Rule | Phases survived | Second-workspace applied | Pigskin-coupled | Graduable? |
|---|---|---|---|---|
| `tanstack.md` — workspace structure | 0 (just written) | no | yes (file:line) | not yet |
| `wire.md` — buf + connect-web | 0 | no | yes (file:line) | not yet |
| `mobile.md` — iOS Safari checklist | 0 | no | mostly generic | closest to ready |
| `styling.md` — Tailwind + shadcn + Nocturne | 0 | no | yes (Nocturne-specific) | tokens portion needs abstraction |

Reassess after Phase 1 (board polish) and Phase 2 (admin console) ship.

## Rule-specific promotion notes

### `tanstack.md` — workspace structure

To graduate:

- The "no `src/features/{name}/*` slice" position needs Phase 2 (admin
  console) to test whether the flat `src/components/{feature}/`
  shape scales to a second top-level feature without regret. If
  admin and boards both stay flat cleanly, the position is defensible
  upstream. If admin earns the feature slice, the rule graduates as
  "adopt the slice when {criteria}" rather than "skip the slice."
- The route file shape (loader/component/pendingComponent/errorComponent)
  is stable in the framework itself — this section can graduate
  independently of workspace structure.

### `wire.md` — codegen + client

To graduate:

- The `local: [node, path-to-pnpm-binary]` buf plugin form needs
  validation in a non-pnpm workspace (yarn, npm). If the pattern
  works with `local: node_modules/.bin/protoc-gen-es` in npm/yarn
  too, graduate; if not, note the pnpm-specific caveat in the
  upstream rule.
- The "no repository / mapper indirection" position needs one of:
  a mutation-heavy phase (Phase 3 MockDraft) confirming direct-import
  still holds, OR a Phase-1 board-polish that surfaces a case where
  the wire shape and UI shape diverge (adopt the mapper for that
  specific case; keep direct-import as the default).
- The `create()` helper convention is stable in `@bufbuild/protobuf`
  v2 — safe to graduate anytime.

### `mobile.md` — iOS Safari checklist

To graduate:

- The seven-item checklist is stack-agnostic (applies to any
  Vite/Next/SvelteKit frontend targeting Safari). Closest to
  graduable — the only pigskin-coupled bit is the file:line
  citations.
- To promote: replace `web/app/src/styles/globals.css` refs with
  generic file names, keep the seven items intact.
- The "test on device, not emulator" clause is universal.
- PWA extras section stays deferred; graduate as-is (it's already
  written as "add these when the app installs").

### `styling.md` — Tailwind + shadcn + Nocturne

To graduate cleanly, split into two files upstream:

1. **`styling.md`** — generic Tailwind + shadcn discipline (v3 pin,
   copy-paste-not-dependency, `cn` helper, `content` glob, two-tier
   token pattern)
2. **`design-system/nocturne.md`** (or wherever design-system rules
   live in dot-claude) — the Nocturne-specific discipline (dark
   ground, outlined primaries, dense scale, fading rules)

The two-tier "static → theme, runtime-mixed → CSS custom properties"
pattern is a design-system-agnostic pattern worth graduating first.
The Nocturne-specific "one bold move" clause is Nocturne's identity,
not a graduable convention.

## Graduation workflow

When a rule earns graduation:

1. File an issue against `mentaurolabs/dot-claude` describing:
   - The pattern
   - Two-phase pigskin evidence
   - Second-workspace evidence
   - What existing `dot-claude/rules/web/*` content it supersedes,
     if any
2. Open a PR against `dot-claude` adding the rule to
   `rules/web/stacks/tanstack/{name}.md`
3. Once merged upstream, remove the pigskin-local copy in a
   follow-up pigskin PR — the workspace inherits from dot-claude
   after that
4. Note the graduation in this file's per-rule status table
