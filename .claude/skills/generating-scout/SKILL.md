---
name: generating-scout
description: Generates a standardized fantasy scouting report for a division or team, writes the raw markdown to data/{source}/{year}/raw/{scope}.md, and returns the file path. Delegates research (news, injuries, snap/target trends, matchup notes, citations) to the scout-researcher subagent so the parent context stays clean. Reads existing scouts in the same tree for continuity. Trigger with 'generate scout', 'new scout report', 'preseason scout', 'weekly scout', 'draft a scout', 'scout the AFC East', 'scout for week 3'.
allowed-tools: "Task, Read, Glob, Bash(ls:*), Bash(mkdir:*), Bash(date:*)"
argument-hint: "preseason <division> [--as <source>] | weekly <team|division> <week> [--as <source>]"
model: inherit
---

# Generating Scout

Front door for scout report generation. Delegates the heavy research to the
`scout-researcher` subagent; owns argument parsing, source-slug resolution,
file layout, and template selection.

Tier: T1. Writes a new file under `data/{source}/{year}/raw/{scope}.md`;
does not mutate existing scouts, does not touch postgres, does not commit.

## Overview

Scout reports are the pigskin-domain input for LLM-authored team + player
analysis. They land as markdown under `data/{source}/{year}/raw/` in a
standardized shape (YAML frontmatter + section spine per template), so
the downstream `extracting-scout` skill can parse them into normalized
JSON without per-scout customization.

**Source-agnostic design.** The pipeline treats every scout the same way
regardless of which LLM or vendor produced it. The top-level directory
names the source (`claude`, `chatgpt`, `gemini`, `manual`, ...); the
frontmatter carries specific model metadata for provenance and
downstream analysis ("do Claude's grades correlate differently with ADP
than GPT-4's?"). Because this skill is triggered inside a Claude
session, the default source slug is `claude`.

Two templates today:

- `preseason-v1` — division-scoped (`afc-east`, `nfc-north`, ...). One
  scout per division. Grades team environment, per-player commentary,
  draft priorities.
- `weekly-v1` — narrower scope (`week-{N}-{team}` or
  `week-{N}-{division}`). In-season: injuries, snap/target trends,
  waivers, matchup outlook.

## When to use

- "Generate a preseason scout for the AFC East"
- "Draft a weekly scout for BUF, week 3"
- "New scout report for the NFC North"

Do NOT use for:

- Hand-authored league scoring notes → save to
  `.claude/memory/notes/` directly.
- Loading an already-generated scout into postgres → use
  `loading-scout` (skeleton pending).

## Workflow

1. **Parse args.** Two shapes:
   - `preseason <division> [--as <source>]`
   - `weekly <scope> <week> [--as <source>]`

   Reject anything else with a one-line usage message.

2. **Resolve `source` slug.** Default: `claude`. If the user passed
   `--as <slug>`, use that (accepts any kebab-case slug — no
   enumerated list, so `manual` / `human` / experimental slugs work
   without a code change).

3. **Resolve output path.**
   - Year defaults to the current NFL season year (Jul–Feb → that
     year; Mar–Jun → previous year). Confirm with the user only if
     ambiguous.
   - Preseason: `data/{source}/{year}/raw/{division}.md` — division
     slug like `afc-east`.
   - Weekly: `data/{source}/{year}/raw/week-{N}-{scope}.md`.

4. **Refuse to overwrite.** If the target path exists, stop and tell
   the user: "Scout already exists at {path}. Delete it or choose a
   different scope to regenerate." Never silently clobber a scout —
   regeneration is the user's call.

5. **Read the template.** Load `templates/preseason.md` or
   `templates/weekly.md` from this skill's directory.

6. **Read prior scouts for continuity.** `Glob` for other scouts in the
   same `data/{source}/{year}/raw/` tree AND (as fallback) other
   sources' trees under `data/*/{year}/raw/`. Read up to 2 nearby ones
   — the researcher agent uses them as tone/format anchors.

7. **Invoke `scout-researcher`.** Pass:
   - `scope`
   - `output_path`
   - `template_path`
   - `source_slug` (so the agent writes the correct `source:` frontmatter
     value)
   - `prior_scout_paths`

   The agent writes the file and returns `WROTE: <path>`.

8. **Verify + report.** Confirm the file exists and starts with valid
   YAML frontmatter containing at minimum `source`, `model`,
   `generator`, `template`, `generated_at`, `scope`. Return the path
   and a one-line summary ("Wrote {path} — source={source},
   model={model}").

## Refusal conditions

- Malformed args → usage message and stop.
- Target path already exists → refuse; do not offer to overwrite.
- Agent returns `BLOCKED: <reason>` → surface the reason to the user
  and stop. Do not retry.

## Validation

- Written file MUST start with `---\n` (YAML frontmatter fence).
- Frontmatter MUST contain `source`, `model`, `generator`, `template`,
  `generated_at`, `scope`, `citations`.
- If either check fails, tell the user the file was written but does
  not match the contract. Do not delete it — let the user inspect.

## If you cannot complete the task

Report the specific step that failed and stop. Do not stage or commit
the file regardless of outcome.
