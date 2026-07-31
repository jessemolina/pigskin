# pigskin local rules

Workspace-local conventions that supersede `mentaurolabs/dot-claude/rules/*`
for this repository. Same mechanism (path-globbed frontmatter, auto-loaded
into agent context), higher precedence.

## Why local

pigskin is the org's alpha-framework stress test — the same discipline
applies to conventions. Prototype the shape locally where it can iterate
cheaply next to the code it governs; graduate a pattern to `dot-claude`
only after it has survived multiple phases and re-applied outside pigskin.

The pattern mirrors what pigskin already does with framework code
(RFCs against `go-*` repos file only after the prototype earns them —
see `CLAUDE.md` "framework stack stress test"). This directory does
the same for `rules/`.

## Precedence

When an agent's context contains both a pigskin-local rule and an
upstream `dot-claude/rules/*` rule that cover the same territory,
**the local rule wins.** Every local rule opens with an explicit
supersession line to make this unambiguous in-context.

The upstream `dot-claude/rules/web/*` tree is currently mid-refactor
(three "refactor / over complicated standards" commits in a row) and
prescribes a full DDD-style feature slice that doesn't fit read-heavy
SPAs backed by strongly-typed RPC contracts. pigskin's local rules
describe the leaner shape that actually shipped in Phase 0 (#72) and
carry graduation criteria for what would need to be true before each
pattern earns an upstream PR.

## Layout

```
.claude/rules/
├── README.md                 # this file
└── web/
    └── tanstack/             # activates on vite.config.* + src/routes/**
        ├── tanstack.md       # workspace structure, router codegen
        ├── wire.md           # buf + connect-web + loader shape
        ├── mobile.md         # iOS Safari 7-item checklist
        ├── styling.md        # Tailwind + shadcn + Nocturne tokens
        └── graduation.md     # per-pattern upstream criteria
```

## Graduating a rule upstream

Read `web/tanstack/graduation.md` for per-pattern criteria. In short: a
rule graduates when (1) it has survived at least two pigskin phases
without revision, and (2) it has re-applied cleanly in one other
workspace (a `web-*` repo, a scratch project, or a documented review
against an org peer's frontend). At that point the pattern earns a PR
against `mentaurolabs/dot-claude/rules/web/stacks/tanstack/`; the
local copy stays as a same-repo cache until the upstream lands, then
is removed.
