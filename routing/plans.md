# Plans, access and fallbacks

Source: the plan snapshot of 2026-11-05 from the old program (`v0.2.0:internal/routing/metrics.go`
and `access.go`), read 2026-12-08. Check the linked pages before relying on prices and
allowances. Plan names describe how a user signs in or is billed; which models an
account really offers is confirmed in the client.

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
| Claude Code | Haiku 5.5, Sonnet 5.5, Opus 5.5 | – |
| Codex | GPT-6 Luna, GPT-6.1 Sol, GPT-6.1 Terra, GPT-6.2 Sol, GPT-6.2 Astra | ChatGPT Free and Go: only GPT-6 Luna, not configurable |
| Copilot | `auto` (Copilot Fusion), Claude, GPT and Gemini models; current list in `copilot.md` | Copilot Free and Student: only `auto` (snapshot 2026-11-05) |
| Antigravity | `auto`, Gemini 4 models | Antigravity baseline and Google AI Plus: only `auto` (snapshot 2026-11-05) |
| Gemini CLI | `auto` | – |
| Local model | `auto` in Claude Code and Codex | – |

Which effort to use per model is in the harness's routing file; this table only says
what a plan offers.

## Rules

- List only one of `gemini_pro` and `gemini_plus`.

## Fallback chain when a usage limit is hit (decided 2026-12-08)

Always: run the `handoff` skill, then continue in the fallback tool. Take a fallback
only from plans the user owns, in this order:

| Order | Tool | Model |
|---|---|---|
| 1 | GitHub Copilot | The role table in `copilot.md`, not the Claude model of the primary. On a plan that offers only `auto` (Free, Student): `auto`. |
| 2 | Antigravity | The account's models; on Google AI Plus or the baseline only `auto`. |
| 3 | Codex | The role table in `codex.md`; needs ChatGPT Plus or higher. |

Research tries Antigravity first, then Copilot, then Codex, because long documents are
what Gemini is good at.

The old program's automatic chooser (presets and penalty scores, `v0.2.0:internal/routing/routing.go`)
is gone; this table replaces it.

## Open questions

- Copilot Student and Google AI Plus offering only `auto` is from the 2026-11-05
  snapshot. Check `/model` in Copilot and the model picker in Antigravity on the home
  machine.
