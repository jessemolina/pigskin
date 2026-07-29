---
scope: {SCOPE_SLUG}
source: {SOURCE_SLUG}
model: {MODEL_ID}
model_family: {MODEL_FAMILY}
generator: {GENERATOR_ID}
template: preseason-v1
generated_at: {ISO_8601}
citations:
  - {URL}
  - {URL}
---

<!--
Frontmatter field meanings (fill every one; do not leave placeholders):
  scope          Kebab-case scope slug matching the file's basename (minus extension).
                 Preseason: division slug (afc-east, nfc-north, ...).
  source         Top-level source slug matching the containing folder under data/.
                 Values today: claude | chatgpt | gemini | manual | ... (extensible).
  model          Specific versioned model ID (e.g., claude-opus-4-7, gpt-4-turbo-2024-04-09).
  model_family   Broad family for aggregate analysis (claude | chatgpt | gemini | ...).
  generator      Pipeline component that produced this file. If this skill's agent wrote
                 it: `scout-researcher@<template-version>` (e.g., `scout-researcher@preseason-v1`).
                 If hand-authored: `manual`.
  template       Template version this md conforms to. Must match the `template` enum in
                 the extractor schema. Change only when the section spine changes.
  generated_at   ISO 8601 UTC timestamp.
  citations      Top-level URLs drawn on. Full reference-link block sits at the bottom.
-->

# {DIVISION_LABEL} — {YEAR} Fantasy Scouting

Grades combine previous-season performance, projected personnel for the coming season, and current training-camp information.

<!--
Repeat the team block below once per team in the division (4 teams for AFC/NFC divisions).
Grade values MUST come from the frozen enum: Elite | Above Average | Average | Below Average | Weak.
Do not invent intermediate labels ("Very Good", "Elite-plus", "Average-plus"). Ordinal semantics live
downstream in the domain layer; the raw md carries only the canonical label.
-->

## {TEAM_NAME}

**{PRIOR_YEAR}:** {ONE-TO-TWO-SENTENCE BASELINE — record, points scored, points allowed, headline offensive/defensive stat.} ([source-key][N])

**Offensive line: {GRADE}.** {ONE-SENTENCE JUSTIFICATION — continuity, additions, ranking source.} ([source-key][N])

**Defense: {GRADE}.** {ONE-SENTENCE JUSTIFICATION — key additions, prior-year rank, expected game scripts.} ([source-key][N])

**Fantasy**

* **{PLAYER NAME}:** {TIER} {ONE-SENTENCE COMMENTARY WITH VERDICT}.
* **{PLAYER NAME}:** {TIER} {ONE-SENTENCE COMMENTARY WITH VERDICT}.
* **{PLAYER NAME}:** {TIER} {ONE-SENTENCE COMMENTARY WITH VERDICT}.
* **{PLAYER NAME}:** {TIER} {ONE-SENTENCE COMMENTARY WITH VERDICT}.

**Verdict:** {ONE-TO-TWO-SENTENCE SUMMARY OF THE TEAM AS A FANTASY ENVIRONMENT AND PRIMARY TARGET.}

---

<!-- Repeat the team block above for each remaining team. -->

## Division board

| Team | Offensive line | Defense | Fantasy environment | Primary target | Main concern |
| ---- | -------------- | ------- | ------------------- | -------------- | ------------ |
| {TEAM} | {GRADE} | {GRADE} | {GRADE} | {PLAYER} | {ONE-LINE CONCERN} |
| {TEAM} | {GRADE} | {GRADE} | {GRADE} | {PLAYER} | {ONE-LINE CONCERN} |
| {TEAM} | {GRADE} | {GRADE} | {GRADE} | {PLAYER} | {ONE-LINE CONCERN} |
| {TEAM} | {GRADE} | {GRADE} | {GRADE} | {PLAYER} | {ONE-LINE CONCERN} |

### Draft priorities

1. **{PLAYER NAME}** — {ONE-SENTENCE RATIONALE}.
2. **{PLAYER NAME}** — {ONE-SENTENCE RATIONALE}.
3. **{PLAYER NAME}** — {ONE-SENTENCE RATIONALE}.
4. **{PLAYER NAME}** — {ONE-SENTENCE RATIONALE}.
5. **{PLAYER NAME}** — {ONE-SENTENCE RATIONALE}.
6. **{PLAYER NAME}** — {ONE-SENTENCE RATIONALE}.

{OPTIONAL CLOSING PARAGRAPH — the two or three most consequential unknowns going into the season.} ([source-key][N])

[1]: {FULL_URL} "{TITLE_OR_ONE_LINE_DESCRIPTION}"
[2]: {FULL_URL} "{TITLE_OR_ONE_LINE_DESCRIPTION}"
