---
name: extracting-scout
description: Extracts a raw scout markdown at data/{source}/{year}/raw/{scope}.md into normalized JSON at data/{source}/{year}/normalized/{scope}.json, matching schemas/scout.json. Source-agnostic — walks any LLM-vendor tree (claude, chatgpt, gemini, manual, ...). Deterministic-ish LLM one-shot with structured output — no research, no synthesis, just faithful transcription of the template's canonical fields (grades as enum strings, priorities in order, player commentary verbatim). Preserves model metadata from the raw md's frontmatter. Trigger with 'extract scout', 'normalize scout', 'scout to json', 'parse scout markdown'.
allowed-tools: "Read, Write, Glob, Bash(ls:*), Bash(mkdir:*), Bash(jq:*)"
argument-hint: "<raw-md-path> | all <year> [<source>]"
model: inherit
---

# Extracting Scout

Turns a scout markdown into normalized JSON matching `schemas/scout.json`.
No research, no synthesis, no re-grading — faithful transcription only.
Grades are preserved as enum strings; ordinal / one-hot / other encodings
are downstream concerns. Model metadata from the raw md's frontmatter is
carried into the JSON verbatim so downstream analysis can compare models.

Tier: T1. Writes JSON under `data/{source}/{year}/normalized/{scope}.json`;
does not mutate the raw md, does not touch postgres, does not commit.

## Overview

The extractor's contract with `generating-scout`:

- **Input contract**: a raw md with valid YAML frontmatter and a section
  spine matching `preseason-v1` or `weekly-v1`.
- **Output contract**: a JSON file conforming to `schemas/scout.json`.
  Every field the schema marks as `required` MUST be present.

**Source-agnostic**: reads and writes under whatever `{source}` slug the
raw md lives in. Batch mode walks every source tree under
`data/*/{year}/raw/` unless a specific source is passed.

The extraction step is where the pipeline goes from "human-readable
scout" to "machine-queryable data." Grades stay as strings
(`"Elite"`, `"Above Average"`, ...); the domain layer's value object
owns ordinal semantics when the scout aggregate lands.

## When to use

- "Extract the AFC East scout" → single-file mode.
- "Extract all 2026 scouts" → batch mode, all sources.
- "Extract all 2026 claude scouts" → batch mode, one source.
- After `generating-scout` writes a new raw md, before `loading-scout`.

Do NOT use for:

- Regrading or re-writing scout content → regenerate via
  `generating-scout` instead.
- Loading into postgres → `loading-scout` (skeleton).

## Workflow

1. **Parse args.** Three shapes:
   - `<raw-md-path>` — single file.
   - `all <year>` — batch: enumerate every `.md` under
     `data/*/{year}/raw/` (all source slugs).
   - `all <year> <source>` — batch: enumerate every `.md` under
     `data/{source}/{year}/raw/` only.

2. **Read the schema.** Load `schemas/scout.json` from this skill's
   directory. It is the extraction contract.

3. **For each raw md:**

   a. **Validate frontmatter.** Must have `scope`, `source`, `model`,
      `generator`, `template`, `generated_at`, `citations`. If missing,
      skip with a warning; do not fabricate values.

   b. **Assert path/frontmatter agreement.** The `source` frontmatter
      value MUST match the source slug in the md's path
      (`data/{source}/{year}/raw/...`). Mismatch → fail with a
      specific error.

   c. **Read the body.** Use the template value from frontmatter
      (`preseason-v1` / `weekly-v1`) to pick the parsing shape.

   d. **Extract deterministically.** For every schema field, transcribe
      the corresponding md region. Rules:
      - Model metadata (`source`, `model`, `model_family`, `generator`,
        `generated_at`, `template`, `citations`) copied verbatim from
        frontmatter into the JSON top level.
      - Grades MUST match the frozen enum exactly. Non-enum grade
        ("Very Good", "Elite-plus") fails the file with a specific
        error naming the offending grade + team. Do NOT silently
        coerce.
      - Player commentary is verbatim from the md (no summarization,
        no rewording).
      - Priorities preserve the numeric order from the md.
      - Reference-link URLs at the bottom become the `citations` array
        of `{key, url, title}` objects. Frontmatter `citations` and
        body reference-link URLs SHOULD align; when they diverge, the
        body reference-link block wins (it's the citation-of-record).

   e. **Validate citations against the allowlist.** Load
      `../generating-scout/allowed-domains.txt` (path relative to this
      skill directory). For every citation URL, extract the host and
      require it (or its parent domain, one level up) to match a
      non-comment, non-blank line in the allowlist. Any off-list
      citation fails the file with a specific error listing every
      offending `{key, url, host}` triple.

      Rationale: the raw md may have been generated at a time when the
      harness permission list was looser or the agent slipped a
      soft-preference citation past the guardrail. Validating at
      extract time is the honest gate — no off-list citation reaches
      normalized JSON, and by extension no off-list citation reaches
      postgres downstream.

   f. **Resolve output path.** Same `{source}/{year}/{scope}` as the
      raw md, written to
      `data/{source}/{year}/normalized/{scope}.json`. Create the
      directory if missing.

   g. **Refuse to overwrite silently.** If the normalized file exists
      and its content differs from the new extraction, ask before
      writing. Byte-identical re-extraction is a no-op (report and
      continue).

4. **Report.** Per-file:
   `{path} → {out_path} (source={source}, model={model}, {N} teams, {M} players, {P} priorities)`
   or the failure reason. Batch mode: totals per source at the end.

## Refusal conditions

- Missing frontmatter → skip with warning, list at end.
- Frontmatter `source` mismatches path source slug → fail that file.
- Non-enum grade → fail that file with the specific offending value.
- Template value not in `[preseason-v1, weekly-v1]` → fail that file.
- Citation URL host not in `allowed-domains.txt` → fail that file with the
  list of off-list citations.
- Schema validation of the produced JSON fails → fail that file, do not
  write.

## Validation

Before writing, the produced JSON MUST validate against
`schemas/scout.json`. If a schema-check tool is present, use it;
otherwise inspect structurally (required top-level keys, grade enum
membership, non-empty priorities array for preseason).

## If you cannot complete the task

Report the specific file + specific field that failed. Do not write a
partial JSON. Do not delete the raw md.
