# pigskin skills

Repo-local skills for the scout data pipeline. Follow the
mentaurolabs `dot-claude` standard (gerund names, T0/T1/T2 tiers,
frontmatter-first).

## Pipeline shape

```
scout-researcher (agent)          extracting-scout        loading-scout
    │  research + WebFetch            │  LLM structured        │  postgres
    │  writes raw md                  │  output → JSON         │  upsert
    ▼                                 ▼                        ▼
data/{source}/{year}/         data/{source}/{year}/       pigskin
  raw/{scope}.md                normalized/{scope}.json      (deferred)
    ▲
    │  triggered by
generating-scout (skill)
```

## Source-agnostic layout

The pipeline treats every scout the same way regardless of who produced
it. Top-level directory names the source; frontmatter carries the
specific model version.

```
data/
├── claude/2026/raw/{scope}.md         ← Claude scouts (default when this
│   └── ...                              pipeline runs; Claude Code invokes it)
├── chatgpt/2026/raw/{scope}.md        ← ChatGPT scouts imported here
│   └── ...
├── gemini/2026/raw/{scope}.md         ← Future
├── manual/2026/raw/{scope}.md         ← Human-authored scouts
└── fantasypros/2026/raw/{scope}.csv   ← Vendor tabular (different pipeline)
```

Frontmatter carries the specific model + generator provenance so
downstream analysis can compare across sources ("do Claude Sonnet's
grades correlate more tightly with ADP than GPT-4's?").

## Skills

| Skill                | Tier | Purpose                                                                       | Invoke                                                                    |
|----------------------|------|-------------------------------------------------------------------------------|---------------------------------------------------------------------------|
| `generating-scout`   | T1   | Front door for scout generation. Delegates research to the agent.             | `preseason <division> [--as <source>]` or `weekly <scope> <week> [--as]` |
| `extracting-scout`   | T1   | Turn a raw scout md into normalized JSON matching `schemas/scout.json`.       | `<raw-md-path>` or `all <year> [<source>]`                                |
| `loading-scout`      | T1   | SKELETON — will load JSON into postgres once the scout aggregate lands.       | (not yet)                                                                 |

## Agents

| Agent              | Purpose                                                    | Invoked by            |
|--------------------|------------------------------------------------------------|-----------------------|
| `scout-researcher` | Voluminous WebSearch + WebFetch; writes one scout md file. | `generating-scout`    |

## Manifest fields (raw md frontmatter → normalized JSON)

Every raw md and normalized JSON carries the same provenance block:

| Field          | Meaning                                                                          | Example                          |
|----------------|----------------------------------------------------------------------------------|----------------------------------|
| `scope`        | Kebab-case scope slug (matches file basename)                                    | `afc-east`, `week-3-BUF`         |
| `source`       | Top-level source slug (matches folder under `data/`)                             | `claude`, `chatgpt`, `manual`    |
| `model`        | Specific versioned model                                                         | `claude-opus-4-7`, `gpt-4-turbo` |
| `model_family` | Broad family for aggregate analysis                                              | `claude`, `chatgpt`, `gemini`    |
| `generator`    | Pipeline component that produced it                                              | `scout-researcher@preseason-v1`  |
| `template`     | Template version, enum-constrained                                               | `preseason-v1`, `weekly-v1`      |
| `generated_at` | ISO 8601 UTC                                                                     | `2026-07-28T20:15:00Z`           |
| `citations`    | URLs backing claims (full reference-link block at bottom of raw md is canonical) | `["https://espn.com/..."]`       |

## Citation allowlist

`.claude/skills/generating-scout/allowed-domains.txt` is the source of
truth for trusted citation sources. Two enforcement points:

1. **Author-time (soft):** `scout-researcher` reads the file and MUST
   only cite URLs whose host matches an entry. When the agent finds
   relevant content off-list, it drops the claim or finds an on-list
   equivalent.
2. **Extract-time (hard):** `extracting-scout` validates every citation
   URL against the same file. Off-list citation → whole file fails
   extraction with the offending `{key, url, host}` listed.

The harness's `.claude/settings.local.json` `permissions.allow`
independently gates `WebFetch(domain:...)` at request time — keep it in
rough sync with `allowed-domains.txt`. If the harness prompts for a
domain in the allowlist, add the matching `WebFetch(domain:...)` entry
to `settings.local.json`.

Adding a domain is a trust decision (edit the file with rationale in
the surrounding comment block); removing one is cheap.

## Design rationale

- **Source-agnostic, model-explicit.** Same code path handles Claude,
  ChatGPT, Gemini, or human-authored scouts. Provenance travels in
  frontmatter → JSON → (eventually) postgres columns. Model comparison
  becomes a query, not a fork in the pipeline.

- **Skills-first, MCP-deferred.** Skills are the cheapest LLM tools
  already in the harness. Each stage is a skill so ergonomics + failure
  modes surface early. MCP tools for read-side query land in a later
  phase, once the domain aggregate for scout data exists and the
  read-side surface stabilizes.

- **LLM as one-shot transformer, not runtime ETL.** `extracting-scout`
  uses structured-output LLM per md, small-N (8 scouts × 1-2 refreshes
  per season). Defensible where sd-workspace correctly rejects LLM in
  streaming ETL.

- **Encoding lives downstream.** Grades are enum strings in the raw md
  and the normalized JSON. Ordinal (`Elite=4, ...`) lands on the
  domain value object when the scout aggregate exists. One-hot /
  embeddings live in an analytics layer downstream of that. The
  extractor stays dumb about encoding on purpose.

- **Standardization = templates + JSON schema.** Every raw md is
  frontmatter-fenced and follows a section spine from
  `generating-scout/templates/`. The extractor's `schemas/scout.json`
  is the machine-readable contract. Neither can drift without breaking
  the other.

## Progression

1. **Skills-only (now)** — each stage triggered manually.
2. **Orchestrator agent** — one command runs generate → extract → load
   (when loader unblocks).
3. **Graduate stable transforms to `scripts/`** — deterministic pieces
   move out of skill bodies into checked-in Python/Go under `scripts/`.
4. **MCP-served read side** — normalized data exposed as queryable
   tools for agentic draft prep.
