# Plans, access and fallbacks

Source: `v0.2.0:internal/routing/access.go`, `v0.2.0:internal/routing/routing.go` and `v0.2.0:internal/routing/metrics.go`, read 2026-12-08. Prices
and allowances are the `v0.2.0:internal/routing/metrics.go` plan snapshot of 2026-11-05; check the linked pages
before relying on them. Plan names describe how a user signs in or is billed; which models
an account really offers is confirmed in the client.

## Plans (snapshot 2026-11-05)

"Company" plans are run by an organization; "metered" plans bill per use instead of an
included allowance.

| Plan id | Plan | Tool | Company | Metered | Price | Allowance |
|---|---|---|---|---|---|---|
| `claude_pro` | Claude Pro | Claude Code | | | – | Usage shared across Claude surfaces; see Claude's usage screen |
| `claude_max` | Claude Max | Claude Code | | | $100/month | 5x Pro usage per five hours and per week |
| `claude_ultra` | Claude Ultra | Claude Code | | | $200/month | Verified accounts: 10x Pro weekly usage, no five-hour limit |
| `claude_team` | Claude Team | Claude Code | yes | | $20 standard / $100 premium per seat/month annually ($25 / $125 monthly) | Premium seats get 5x standard usage |
| `claude_enterprise` | Claude Enterprise | Claude Code | yes | | – | By contract and seat |
| `claude_api` | Claude API / cloud provider | Claude Code | yes | yes | – | Token billing by provider and region |
| `chatgpt_free` | ChatGPT Free | Codex | | | $0 | Luna in the desktop app, subject to rollout |
| `chatgpt_go` | ChatGPT Go | Codex | | | $8/month | Luna in the desktop app, subject to rollout |
| `chatgpt_plus` | ChatGPT Plus | Codex | | | $20/month | Varies by model; local and cloud tasks share it |
| `chatgpt_pro` | ChatGPT Pro | Codex | | | $100, $200 or $500/month | No five-hour limit for local messages |
| `chatgpt_business` | ChatGPT Business | Codex | yes | | $20/user/month annually, $25 monthly | Credit-based workspaces have separate terms |
| `chatgpt_edu` | ChatGPT Edu | Codex | yes | | – | By agreement |
| `chatgpt_enterprise` | ChatGPT Enterprise | Codex | yes | | – | By agreement |
| `codex_api` | Codex API | Codex | yes | yes | – | The API project pays; its rate limits apply |
| `copilot_free` | Copilot Free | Copilot | | | $0 | 2,000 inline completions/month; chat and agent draw on AI credits |
| `copilot_student` | Copilot Student | Copilot | | | $0 for verified students | Model selection is Auto |
| `copilot_pro` | Copilot Pro | Copilot | | | $10/month | 1,500 AI credits/month (1,000 base + 500 flex) |
| `copilot_pro_plus` | Copilot Pro+ | Copilot | | | $39/month | 7,000 AI credits/month (3,900 + 3,100) |
| `copilot_max` | Copilot Max | Copilot | | | $100/month | 20,000 AI credits/month (10,000 + 10,000) |
| `copilot_business` | Copilot Business | Copilot | yes | | $19/seat/month | 1,900 AI credits per seat in the org pool; models by org policy |
| `copilot_enterprise` | Copilot Enterprise | Copilot | yes | | $39/seat/month | 3,900 AI credits per seat in the org pool; models by org policy |
| `copilot_access` | Copilot Access | Copilot | yes | yes | $0 with GitHub Enterprise Cloud, else $10/user/month | Metered from first use, no included credits |
| `antigravity_free` | Antigravity (baseline) | Antigravity | | | – | Check Antigravity for quota and reset time |
| `gemini_plus` | Google AI Plus | Antigravity | | | – | Confirm Antigravity access separately |
| `gemini_pro` | Google AI Pro | Antigravity | | | – | Confirm models in the account |
| `gemini_ultra` | Google AI Ultra | Antigravity | | | – | Confirm models in the account |
| `gemini_enterprise` | Antigravity for Gemini Enterprise | Antigravity | yes | yes | – | Company Google Cloud access |
| `gemini_api` | Gemini CLI API / Vertex AI | Gemini CLI | yes | yes | – | By API, billing project and region |
| `company_gateway` | Company gateway | any | yes | yes | – | Client and model ids from IT |
| `local_model` | Local model | Claude Code or Codex | yes | | – | A model already configured in a compatible client |

1 Copilot AI credit = $0.01 (Copilot prices, read 2026-12-08). Older plan names still
read: `gemini` means `gemini_pro`; `copilot` and `chatgpt` are generic Copilot and
ChatGPT plans.

## Which plan offers which models (read 2026-12-08)

| Tool | Models | Restrictions |
|---|---|---|
| Claude Code | Haiku 5.5 (fast, medium), Sonnet 5.5 (standard, high), Opus 5.5 (deep, medium) | – |
| Codex | GPT-6 Luna (fast), GPT-6.1 Sol (standard; medium, xhigh), GPT-6.1 Terra (standard), GPT-6 Astra (deep; low, medium, xhigh) | ChatGPT Free and Go: only GPT-6 Luna, not configurable |
| Copilot | `auto` (account default), Haiku, Sonnet, Opus 5.5, GPT-6.1 Sol, Gemini 4 Argon | Copilot Free and Student: only `auto` |
| Antigravity | `auto`, Gemini 4 Argon | Antigravity baseline and Google AI Plus: only `auto` |
| Gemini CLI | `auto` | – |
| Local model | `auto` in Claude Code and Codex | – |

The class is fast, standard or deep; the efforts listed are the only ones the Go code
allowed for that model. For Copilot the current choices are in `copilot.md`, which uses
newer models than this list.

## Rules

- List only one of `gemini_pro` and `gemini_plus`.
- Plans-only profiles: a preset needs `claude_pro` or `claude_max` among the plans, and
  without Claude Code chosen nothing is routed.
- Confirmed-models profiles: at least one confirmed model; each must belong to a chosen
  plan, appear once, and be offered by that plan.

## Fallback chain when a usage limit is hit

Always: run the `handoff` skill, then continue in the fallback tool.

### Plans only (older profiles, `Preset.Rows`)

For each task, keep the preset's primary choice and add fallbacks in this order, only
from plans the user owns:

| Order | Tool | Condition | Model |
|---|---|---|---|
| 1 | GitHub Copilot | plan `copilot` | The same Claude model as the primary |
| 2 | Antigravity | `gemini_pro` or `gemini_plus` | Account's choice; shown as "AI Pro" or "confirm access" |
| 3 | Codex | plan `chatgpt` | GPT-6.1 Sol, effort by task (see `codex.md`) |

Research tries Antigravity first, then Copilot, then Codex, because long documents are
what Gemini is good at.

### Confirmed models (newer profiles, `Setup.Rows`)

The user confirms which models each plan really offers. For each task the models are
ranked and the best one is used; the fallback is the next one that is a different tool
or model (one fallback only).

Each task wants a capability level:

| Task | saver | balanced | quality |
|---|---|---|---|
| explore, mechanical | fast | fast | fast |
| hard, review | standard | deep | deep |
| routine | standard | standard | deep |
| research | standard | standard | standard |

A model's penalty, lowest wins:

| Rule | Penalty |
|---|---|
| Each level below the wanted one | 6 |
| Each level above the wanted one | 3 |
| Tool not set up on this machine | +1 |
| Model is `auto` | +1 |
| Metered plan | +1, and +20 more in saver |

Effort: the lowest allowed effort of that model, or the highest when the task wants deep.
A tool's default model is its pick for the routine task.

## Open questions

- The fallback conditions test the generic plan names `copilot` and `chatgpt` only; a
  profile with `copilot_pro` or `chatgpt_plus` gets no Copilot or Codex fallback in the
  plans-only path (`v0.2.0:internal/routing/routing.go:268-272`).
- `HasClaudePlan` ignores `claude_ultra`, `claude_team` and `claude_enterprise`.
- The allowed-effort lists disagree with the never-use lists; see the open questions in
  `claude-code.md` and `codex.md`.
- The Copilot and Antigravity model lists predate GPT-6.2 Sol and the Gemini 4 Neon,
  Carbon and Hydrogen models in the 2026-12-08 reading.
