# Claude Code

Sources: `profiles/home/claude/model-settings.json`, `packs/core/agents/*.md`, FrontierCode
1.1 (read 2026-11-27) and Artificial Analysis (`data/aa-2026-12-08.md`).

## Which benchmark decides (decided 2026-12-08)

Coding roles (explore, routine, implement, hard, review, mechanical) go by the coding
benchmarks: FrontierCode and the Artificial Analysis Coding Agent Index. The
Intelligence Index decides only for research. The AA Coding Agent Index measures Claude
only at max, so for the other efforts FrontierCode stays the reading.

## Roles (FrontierCode 1.1, read 2026-11-27; checked against Artificial Analysis 2026-12-08, no change)

| Role | Model and effort | How |
|---|---|---|
| hard, review | Opus 5.5 at medium | Switch the session to Opus; the `review` agent for reviews |
| routine | Sonnet 5.5 at high | The default model |
| implement | Sonnet 5.5 at high | `implement` agent |
| mechanical | Haiku 5.5 at medium | `mechanic` agent |
| explore | Haiku 5.5 at medium | `scout` agent |
| research | Sonnet 5.5 at high | Main session |

> Reading: FrontierCode 1.1 (2026-11-27), checked against Artificial Analysis (2026-12-08). Pick the cheapest setting that scores near the top for the role. Never use Opus at low, high, xhigh or max, Sonnet at low, medium, xhigh or max, or Haiku at xhigh or max: each is beaten on score and cost by another setting. A second opinion is worth more from another vendor.

- Opus at medium is the strongest Claude setting per task on FrontierCode: the top
  score of the board, 54.6% at $0.80 a task. Nothing Claude above it is worth its cost.
- Sonnet at high is the daily default to save subscription limit, not because it wins.
- Haiku 5.5 at low: 34.8% at $0.06 a task, the cheapest Claude setting; no role uses it.
- On the Intelligence Index (research) Haiku at max scores 37 at $0.41 against Sonnet
  at high 41 at $1.64. Research stays on Sonnet at high for its higher score; Haiku at
  max is the cheaper option for bulk reading.

### Never use (FrontierCode 1.1, read 2026-11-27)

| Model | Never use | Use |
|---|---|---|
| Opus 5.5 | low, high, xhigh, max | medium |
| Sonnet 5.5 | low, medium, xhigh, max | high |
| Haiku 5.5 | xhigh, max | medium, low (high is not listed either way) |

Each listed setting is beaten on score and cost by a neighbouring setting. On the AA
Coding Agent Index (2026-12-08) Haiku at max scores 30 at $2.25 and 1.3 h a task, below
GPT-6.2 Sol at low (37, $0.33): it stays on the list for coding roles.

## Fallbacks (decided 2026-12-08)

Order and plan rules are in `plans.md`. Take a fallback only from plans the user owns.

| Role | Use | Fallback |
|---|---|---|
| explore | Haiku 5.5 medium (`scout`) | Copilot with its own role table (`auto` on Free or Student), then Antigravity |
| routine | Sonnet 5.5 high | Copilot with its own role table (`auto` on Free or Student), then Antigravity |
| implement | Sonnet 5.5 high (`implement`) | Copilot with its own role table (`auto` on Free or Student), then Antigravity |
| hard | Opus 5.5 medium | Copilot with its own role table (`auto` on Free or Student), then Antigravity |
| review | Opus 5.5 medium (`review`) | Copilot with its own role table (`auto` on Free or Student), then Antigravity |
| mechanical | Haiku 5.5 medium (`mechanic`) | Copilot with its own role table (`auto` on Free or Student), then Antigravity |
| research | Sonnet 5.5 high | Antigravity, then Copilot with its own role table |

> When a limit is hit, run the `handoff` skill, then continue in the fallback tool. Say which reading a model choice is based on.

With a ChatGPT plan, Codex (`codex.md`) comes last.

## Model ids and efforts (read 2026-12-08)

| Model | Id | Subagent alias | `effortLevel` in `modelSettings` |
|---|---|---|---|
| Opus 5.5 | `claude-opus-5-5` | `opus` | medium |
| Sonnet 5.5 | `claude-sonnet-5-5` | `sonnet` | high |
| Haiku 5.5 | `claude-haiku-5-5` | `haiku` | medium |

Subagent frontmatter (`packs/core/agents/`): `scout` haiku/medium, `mechanic`
haiku/medium, `implement` sonnet/high, `review` opus/medium.

## Prices (snapshot 2026-11-05)

| Model | API price per 1M (in / cached / cache write / out) | Context / max output |
|---|---|---|
| Haiku 5.5 | $0.10 / $0.01 / – / $0.50 up to 100K input; above: $0.50 / $0.05 / – / $2.50 | 1,000,000 / 128,000 |
| Sonnet 5.5 | $2 / $0.10 / $2.50 (5 min) / $10 | 1,000,000 / 128,000 |
| Opus 5.5 | $4 / $0.20 / $5 (5 min) / $20 | 1,000,000 / 128,000 |

## Artificial Analysis (read 2026-12-08)

Claude models in Claude Code. The Coding Agent Index measures Claude only at max.

| Model | Agent index at max (score, $/task, time) | Intelligence Index by effort (score at $/task) |
|---|---|---|
| Opus 5.5 | 58, $12.61, 1.1 h | max 59 at $10.04, xhigh 58 at $6.05, high 52 at $3.46, medium 48 at $2.45, low 35 at $0.98 |
| Sonnet 5.5 | 56, $11.40, 1.4 h | max 55 at $10.02, xhigh 50 at $4.09, high 41 at $1.64, medium 31 at $0.78, low 26 at $0.51 |
| Haiku 5.5 | 30, $2.25, 1.3 h | max 37 at $0.41, xhigh 35 at $0.25, high 30 at $0.16, medium 25 at $0.09, low 19 at $0.04 |
