# Codex

Codex needs a ChatGPT plan (or an API key). The home profile has none at the moment
(2026-12-08), so Codex is not a fallback there; the tables stay current for when a plan
is added.

## Roles (Artificial Analysis Coding Agent Index v2.1, read 2026-12-08)

Scores were measured in Codex (`data/aa-2026-12-08.md`). Decided 2026-12-08: move from
GPT-6.1 Sol and GPT-6 Astra to the GPT-6.2 models.

| Role | Model and effort | How | Score, $/task, time |
|---|---|---|---|
| hard, review | GPT-6.2 Astra at xhigh | `codex --profile deep` | 53, $3.20, 16.5 min |
| routine | GPT-6.2 Sol at xhigh | default | 50, $0.90, 12.6 min |
| implement | GPT-6.2 Sol at xhigh | default | 50, $0.90, 12.6 min |
| research | GPT-6.2 Sol at xhigh | default (no own reading yet; same as routine) | Intelligence Index 56, $0.65 |
| mechanical | GPT-6.2 Sol at low | `codex --profile quick` | 37, $0.33, 7.2 min |
| explore | GPT-6.2 Sol at low | `codex --profile quick` | 37, $0.33, 7.2 min |

- GPT-6.2 Astra at max scores the same 53 as xhigh for 60% more cost.
- GPT-6.1 Sol at max (52, $1.51) sits between Sol xhigh and Astra xhigh: one point
  below Astra for half the cost. Kept out of the table because the decision was to
  move to 6.2; an option for hard tasks when cost matters.
- Routine uses xhigh as in Copilot (`copilot.md`). GPT-6.2 Sol at medium (45, $0.57)
  is the cheaper choice if a plan's limit runs short.

### Files

`default.toml` sets `model` and `model_reasoning_effort` in `~/.codex/config.toml`
(only these two keys; the Codex app manages the rest). `deep.config.toml` and
`quick.config.toml` are the two profiles. In a company setup, set these only where the
rules of `harness/common.md` ("Company policy") allow; otherwise keep the current models.

| File | `model` | `model_reasoning_effort` |
|---|---|---|
| `profiles/home/codex/default.toml` | `gpt-6.2-sol` | `xhigh` |
| `profiles/home/codex/deep.config.toml` | `gpt-6.2-astra` | `xhigh` |
| `profiles/home/codex/quick.config.toml` | `gpt-6.2-sol` | `low` |

### Never use (Coding Agent Index v2.1, read 2026-12-08)

| Model | Never use | Use | Beaten by |
|---|---|---|---|
| GPT-6.2 Astra | max, high, medium, low | xhigh | max: Astra xhigh; high: 6.1 Sol max; medium: 6.2 Sol xhigh; low: 6.2 Sol low |
| GPT-6.2 Sol | max | low, medium, high, xhigh | max: Sol xhigh |
| GPT-6.1 Terra | max | – | 6.1 Sol max |

## Codex as a fallback for Claude Code

Only with a ChatGPT plan. Then Claude Code roles fall back to Codex with the role table
above.

## Prices (read 2026-12-08)

| Model | API price per 1M (in / cached / cache write / out) | ChatGPT Plus local messages per 5 h | Codex credits per 1M tokens (in / cached / out) |
|---|---|---|---|
| GPT-6 Astra | $10 / $1 / $12.50 / $50 | 5-45 | 250 / 25 / 1,250 |
| GPT-6.1 Sol | $2 / $0.10 / $2.50 / $10 | 15-160 | 50 / 2.5 / 250 |
| GPT-6.1 Terra | $1 / $0.05 / $1.25 (30 min) / $5 | 35-285 | 25 / 1.25 / 125 |
| GPT-6 Luna | $0.10 / $0.01 / $0.125 / $0.50 | 350-3,000 | 2.5 / 0.25 / 12.5 |

- API context for all four: 1,050,000 tokens, 128,000 max output. Above 272,000 input
  tokens, input and cache rates double and output is 1.5x.
- Codex default context on a ChatGPT plan with GPT-6.1 Sol: 500,000 tokens.
- The message ranges are estimates for Plus (and Standard Business); local and cloud
  tasks share the allowance.
- GPT-6.2 API prices were not read for Codex. In Copilot (`data/aa-2026-12-08.md`)
  GPT-6.2 Sol costs the same as GPT-6.1 Sol and GPT-6.2 Astra $8 / $0.40 / $10 / $40.

## Open questions

- GPT-6.2 prices and ChatGPT plan allowances for the GPT-6.2 models are not read yet.
