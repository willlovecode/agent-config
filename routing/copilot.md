# GitHub Copilot CLI

Decided 2026-12-08 (`docs/manual-work-setup.md`, Part 2). Based on the Artificial
Analysis Coding Agent Index v2.1 and Intelligence Index, read 2026-12-08, against
Copilot's usage-based token prices, read on docs.github.com the same day. Raw numbers:
`data/aa-2026-12-08.md`.

## Roles (reading 2026-12-08)

| Role | Model | Id | Effort | Agent index (score, $/task, time) | Intelligence (score, $/task) |
|---|---|---|---|---|---|
| routine, implement | GPT-6.2 Sol | `gpt-6.2-sol` | xhigh | 50, $0.90, 12.6 min | 56, $0.65 |
| explore, mechanical | GPT-6.2 Sol | `gpt-6.2-sol` | low | 37, $0.33, 7.2 min | 41, $0.18 |
| review | Gemini 4 Neon | `gemini-4-neon` | high | not measured at high (xhigh: 59, $6.86) | 60, $3.74 |
| hard (by hand) | Copilot Fusion, tier Max | `auto` with `fusionTier max` | – | 60, $4.13, 29.8 min | not measured |
| research | not decided | – | – | – | – |

- Agent index scores for Sol and Neon were measured in Codex and Antigravity CLI. Expect
  them lower inside Copilot (see the harness note in `README.md`). Copilot Fusion is the
  only entry measured inside Copilot.
- Why these efforts: GPT-6.2 Sol at xhigh is its top Agent index score (max: 49 at $1.22,
  high: 47 at $0.76). Low is the fastest setting in the field. Gemini 4 Neon at high
  gives 60 for $3.74; xhigh adds 2 points for $6.44.
- Review uses Gemini because the code comes from GPT-6.2 Sol: a second opinion from
  another vendor. GPT-6.2 Astra at high scores the same 60 for $2.07, but it is the
  coder's vendor.
- Copilot Fusion is never the default. Switch the session to it with `/model` for a hard
  task. It has no published price; Artificial Analysis' pay-per-token cost was $4.13 a
  task, about a third of Opus 5.5 at max ($12.61). Copilot lists 30% off until 2026-12-31.
- No Claude model has a role (see the dropped list).
- Not yet checked on a machine: that `/model` offers low and xhigh for GPT-6.2 Sol and
  high for Gemini 4 Neon (left and right arrows step through a model's efforts). If not,
  take the nearest level and say so.

## Dropped models (reading 2026-12-08)

| Model | Best reading | Why dropped |
|---|---|---|
| Claude Opus 5.5 | Agent 58 at $12.61 (max, in Claude Code); Intelligence 58 at $6.05 (xhigh), 48 at $2.45 (medium) | GPT-6.2 Astra at xhigh (Intelligence 62 at $2.52) beats every Opus effort; for agent work Fusion scores 60 at $4.13 |
| Claude Sonnet 5.5 | Agent 56 at $11.40 (max); Intelligence 55 at $10.02 (max), 41 at $1.64 (high), 31 at $0.78 (medium) | GPT-6.2 Sol at high: 55 at $0.56; Sol at low: 41 at $0.18 |
| Claude Haiku 5.5 | Agent 30 at $2.25, 1.3 h (max, the only effort measured); Intelligence 25 at $0.09 (medium) | GPT-6.2 Sol at low: Agent 37 at $0.33, 7.2 min. On the Intelligence Index Haiku at low and medium are cheaper than Sol low but score 19 and 25 against 41 |
| Gemini 4 Carbon | Agent 55 at $9.75 (high); Intelligence 60 at $7.76 (high) | Gemini 4 Neon: Agent 59 at $6.86, Intelligence 60 at $3.74 |
| Gemini 4 Hydrogen | Agent 52 at $4.45 (xhigh); Intelligence 54 at $3.16 (xhigh) | GPT-6.2 Astra at high: Agent 52 at $2.37; GPT-6.2 Sol at xhigh: Intelligence 56 at $0.65 |
| GPT-6.2 Astra | Agent 53 at $3.20 (xhigh), 52 at $2.37 (high); Intelligence 62 at $2.52 (xhigh) | Not dominated. Everyday: 2.6 to 3.6 times Sol xhigh's cost for 2 to 3 points. Hard: Fusion scores 60 and was measured in Copilot. Review: same vendor as the coder |
| GPT-6.1 Sol | Agent 52 at $1.51 (max), 21.9 min; Intelligence 55 at $1.27 (max) | Older model. Intelligence: GPT-6.2 Sol at high scores 55 at $0.56. Agent: 2 points over 6.2 Sol xhigh for 68% more cost and 74% more time (not strictly dominated) |
| GPT-6.1 Terra | Agent 49 at $1.53 (max) | GPT-6.2 Sol at xhigh: 50 at $0.90 |
| GPT-6 Luna | Agent 26 at $0.19 (max), 23.5 min | Cheaper than Sol low, but 11 points lower and three times slower; explore and mechanical are chosen on time |
| Grok 4.7 | Agent 42 at $15.35 (xhigh) | Beaten by every model above it |
| MAI Code 2, MAI Code 2 Flash, Claude Sonnet 5, Claude Haiku 4.5, GPT-6 Astra, GPT-6 Sol, GPT-5.6 Sol and Luna, GPT-5.3-Codex | Listed by Copilot, not in the reading | Not rated |

## Prices in Copilot (read 2026-12-08)

Usage-based billing since 2026-06-01; 1 AI credit = $0.01. USD per 1M tokens, default
context tier; the long-context tier price is in brackets.

| Model | Input | Cached | Cache write | Output |
|---|---|---|---|---|
| GPT-6.2 Sol | 2.00 (>272K: 4.00) | 0.10 | 2.50 | 10.00 (>272K: 15.00) |
| Gemini 4 Neon | 3.00 | 0.15 | – | 15.00 |
| GPT-6.2 Astra | 8.00 (>272K: 16.00) | 0.40 | 10.00 | 40.00 (>272K: 60.00) |
| Claude Opus 5.5 | 4.00 | 0.20 | 5.00 | 20.00 |
| Claude Sonnet 5.5 | 2.00 | 0.10 | 2.50 | 10.00 |
| Claude Haiku 5.5 | 0.10 (>100K: 0.50) | 0.01 | 0.125 | 0.50 (>100K: 2.50) |
| Copilot Fusion | no published price | | | |

The full list is in `data/aa-2026-12-08.md`.

## Settings

Copied from `docs/manual-work-setup.md`, Part 2, step 4. `copilot config` uses dot
notation for nested keys. In a company setup, run the model and effort commands only
where the rules of `harness/common.md` ("Company policy") allow; otherwise keep the
current models.

```bash
copilot config model gpt-6.2-sol
copilot config effortLevel xhigh
copilot config fusionTier max
copilot config subagents.agents.scout.model gpt-6.2-sol
copilot config subagents.agents.scout.effortLevel low
copilot config subagents.agents.mechanic.model gpt-6.2-sol
copilot config subagents.agents.mechanic.effortLevel low
copilot config subagents.agents.implement.model gpt-6.2-sol
copilot config subagents.agents.implement.effortLevel xhigh
copilot config subagents.agents.review.model gemini-4-neon
copilot config subagents.agents.review.effortLevel high
copilot config footer.showModelEffort true
copilot config footer.showAiUsed true
```

- If `copilot config` refuses a `subagents.agents...` key, set the same values in
  `/subagents`. If that does not list the custom agents, put `model:` into each
  `%USERPROFILE%\.copilot\agents\<name>.agent.md` instead; effort then cannot be set.
- `fusionTier max` sets the tier for when you pick Fusion with `/model`; `model` keeps
  GPT-6.2 Sol as the default (inferred from the source, not tested).
- Leave `contextTier` unset: `long_context` doubles the price above 272K tokens.
- Check: `copilot config --list` shows the settings. After a week, compare AI credits
  per session and per agent with `--usage-output-file`.

## Open questions

- Research has no Copilot model. The 2026-12-08 table names four roles only.
- The Copilot Fusion model id is given as `auto` in the source; whether `/model` lists it
  under another name was not checked here.
- The source says "every Claude model, at every effort, costs more for the same score
  than a GPT-6.2 model". On the Intelligence Index that is not strictly true for Haiku 5.5
  at low and medium, which are cheaper than any GPT-6.2 setting (they score far lower).
- The fallback table in the global instructions (`~/.claude/CLAUDE.md`, "Model routing")
  sends Claude Code work to "Copilot Sonnet 5.5", "Copilot Opus 5.5" and "Copilot Haiku
  5.5" when a limit is hit, while this table gives Claude models no role in Copilot.
- `v0.2.0:internal/routing/access.go` lists Copilot models `gpt-6.1-sol` and `gemini-4-argon`;
  the 2026-12-08 table uses `gpt-6.2-sol` and `gemini-4-neon`.
