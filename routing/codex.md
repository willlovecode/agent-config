# Codex

Sources: `profiles/home/AGENTS.md` ("Model choice"), `profiles/home/codex/*.toml`,
`v0.2.0:internal/routing/*.go`, and the "Model choice" section of the user's global
`~/.claude/CLAUDE.md` (all read 2026-12-08).

## Roles (FrontierCode 1.1, read 2026-11-27)

| Role | Model and effort | How | FrontierCode score, $/task |
|---|---|---|---|
| hard, review | GPT-6 Astra at max | `codex --profile deep` | 53.3%, $4.59 (the best OpenAI score) |
| routine | GPT-6.1 Sol at medium | default | 50.2%, $0.36 |
| implement | GPT-6.1 Sol at medium | default | 50.2%, $0.36 |
| mechanical | GPT-6.1 Sol at low | `codex --profile quick` | 45.5%, $0.25 |
| explore | GPT-6.1 Sol at low | `codex --profile quick` | 45.5%, $0.25 |
| research | not in the table | – | – |

Files: `default.toml` sets `model` and `model_reasoning_effort` in `~/.codex/config.toml`
(only these two keys; the Codex app manages the rest). `deep.config.toml` and
`quick.config.toml` are the two profiles. In a company setup, set these only where the
rules of `harness/common.md` ("Company policy") allow; otherwise keep the current models.

| File | `model` | `model_reasoning_effort` |
|---|---|---|
| `profiles/home/codex/default.toml` | `gpt-6.1-sol` | `medium` |
| `profiles/home/codex/deep.config.toml` | `gpt-6-astra` | `max` |
| `profiles/home/codex/quick.config.toml` | `gpt-6.1-sol` | `low` |

### Never use (FrontierCode 1.1, read 2026-11-27)

| Model | Never use | Use |
|---|---|---|
| GPT-6 Astra | low, medium, xhigh | max (max is worth it only for Astra) |
| GPT-6.1 Sol | high, xhigh, max | medium, low |

## Codex as a fallback for Claude Code (`v0.2.0:internal/routing/routing.go:281-283`, read 2026-12-08)

When a ChatGPT plan is owned, Claude Code tasks fall back last to Codex with GPT-6.1 Sol:

| Task | Effort |
|---|---|
| explore, mechanical | low |
| routine, review, research | medium |
| hard | xhigh |

## Models the Go code knows (`v0.2.0:internal/routing/access.go:89-92`, read 2026-12-08)

| Model | Id | Class | Efforts allowed |
|---|---|---|---|
| GPT-6 Luna | `gpt-6-luna` | fast | not restricted |
| GPT-6.1 Sol | `gpt-6.1-sol` | standard | medium, xhigh |
| GPT-6.1 Terra | `gpt-6.1-terra` | standard | not restricted |
| GPT-6 Astra | `gpt-6-astra` | deep | low, medium, xhigh |

ChatGPT Free and Go offer only `gpt-6-luna`, in the desktop app, and cannot be
configured from agtk.

## Measured data (model data snapshot 2026-11-05, `v0.2.0:internal/routing/metrics.go`)

| Setting | Output tokens/s | First answer (s) | $ per Intelligence Index task |
|---|---|---|---|
| GPT-6.1 Sol medium | 57 | 6.31 | 0.36 |
| GPT-6.1 Sol xhigh | 55 | 69.80 | 0.76 |
| GPT-6 Astra medium | 51 | 6.49 | 2.73 |
| GPT-6 Astra xhigh | 47 | 103.63 | 3.66 |
| GPT-6.1 Terra medium | 72 | 4.43 | 0.17 |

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

## Newer data, not yet applied (Artificial Analysis, read 2026-12-08)

Models run in Codex. GPT-6 Astra is no longer listed; GPT-6.2 Astra and GPT-6.2 Sol are.

| Setting | Agent index (score, $/task, time) | Intelligence (score, $/task) |
|---|---|---|
| GPT-6.2 Astra max | 53, $5.12, 25.1 min | 62, $4.00 |
| GPT-6.2 Astra xhigh | 53, $3.20, 16.5 min | 62, $2.52 |
| GPT-6.2 Astra high | 52, $2.37, 15.8 min | 60, $2.07 |
| GPT-6.1 Sol max | 52, $1.51, 21.9 min | 55, $1.27 |
| GPT-6.2 Sol xhigh | 50, $0.90, 12.6 min | 56, $0.65 |
| GPT-6.2 Sol high | 47, $0.76, 10.6 min | 55, $0.56 |
| GPT-6.2 Sol medium | 45, $0.57, 8.4 min | 52, $0.41 |
| GPT-6.2 Sol low | 37, $0.33, 7.2 min | 41, $0.18 |
| GPT-6.1 Sol medium | not measured | 46, $0.36 |
| GPT-6.1 Sol low | not measured | 35, $0.16 |

## Open questions

- GPT-6.1 Sol at xhigh: the global table says never use it, but `v0.2.0:internal/routing/routing.go:282` uses it
  as the Codex fallback for hard tasks, and `v0.2.0:internal/routing/access.go:90` allows only medium and xhigh
  for Sol, so the `quick` profile's low is not an allowed effort there.
- GPT-6 Astra: the global table allows only max (the `deep` profile), but `v0.2.0:internal/routing/access.go:92`
  allows low, medium and xhigh, all three on the never-use list.
- GPT-6.2 Sol and GPT-6.2 Astra are measured in Codex (2026-12-08) and look better per
  task than the GPT-6.1 Sol and GPT-6 Astra settings in use; the FrontierCode reading of
  2026-11-27 does not list them. Whether Codex should move is undecided.
- Research has no Codex row.
