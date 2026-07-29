---
scope: week-{N}-{SCOPE_SLUG}
source: {SOURCE_SLUG}
model: {MODEL_ID}
model_family: {MODEL_FAMILY}
generator: {GENERATOR_ID}
template: weekly-v1
generated_at: {ISO_8601}
citations:
  - {URL}
  - {URL}
---

<!--
Frontmatter field meanings — same contract as preseason.md. See that file's frontmatter
comment block for full definitions. Fill every field; do not leave placeholders.
-->

# Week {N} — {SCOPE_LABEL} Fantasy Scouting

Focus is on this week's decisions: matchup outlook, injuries with fantasy impact, snap/target trend shifts, and waiver/streamer candidates. Season-long grades from the preseason scout are not restated.

<!--
Team block below repeats once per team in scope. For a single-team weekly scope, only one block.
Injury status values: Healthy | Questionable | Doubtful | Out | IR.
Trend values: Rising | Stable | Falling.
-->

## {TEAM_NAME} — Week {N}

**Matchup:** {vs/@ OPPONENT} — {ONE-SENTENCE OUTLOOK: pace, implied total, spread implication for game script.} ([source-key][N])

**Injuries with fantasy impact**

* **{PLAYER NAME} ({POS}):** {STATUS} — {ONE-SENTENCE CONTEXT: practice reports, expected snap count, backup situation}. ([source-key][N])
* **{PLAYER NAME} ({POS}):** {STATUS} — {ONE-SENTENCE CONTEXT}.

**Snap / target trends**

* **{PLAYER NAME} ({POS}):** {TREND} — {ONE-SENTENCE CONTEXT: last-3-week snap %, target share, red-zone role}.
* **{PLAYER NAME} ({POS}):** {TREND} — {ONE-SENTENCE CONTEXT}.

**Recommended actions**

* Start: {PLAYER} ({one-line reason})
* Bench: {PLAYER} ({one-line reason})
* Waiver add: {PLAYER} ({one-line reason})

---

<!-- Repeat the team block above for each remaining team in scope. -->

## Streamer candidates (division-wide scope only)

<!-- Omit this section for single-team scopes. -->

**Streaming QB**: {PLAYER} vs {OPPONENT} — {ONE-LINE MATCHUP RATIONALE}.
**Streaming TE**: {PLAYER} vs {OPPONENT} — {ONE-LINE MATCHUP RATIONALE}.
**Streaming D/ST**: {TEAM} vs {OPPONENT} — {ONE-LINE MATCHUP RATIONALE}.

[1]: {FULL_URL} "{TITLE_OR_ONE_LINE_DESCRIPTION}"
[2]: {FULL_URL} "{TITLE_OR_ONE_LINE_DESCRIPTION}"
