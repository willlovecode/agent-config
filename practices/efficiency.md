# Using each harness efficiently

How to get the most work out of each harness's limits or credits. Every point names its
source in this repo; points marked **(unverified)** have none and need checking before an
agent relies on them. Model and effort choices per role are in `../routing/`.

Sources: `docs/ai-agents-expertise.md` (2026-10-07), `docs/research.md` (2026-10),
`v0.2.0:docs/portable-toolkit-design.md`, `99d0745:docs/manual-work-setup.md` (2026-12-08), `README.md`,
`routing/data/aa-2026-12-08.md`, `v0.2.0:internal/routing/metrics.go` (snapshot 2026-11-05),
`checks/budget.mjs`, `catalog/*.yaml`, and the user's global instructions. Read 2026-12-08.

## Every harness

- **Pay for tasks, not tokens.** Pick the model and effort by cost per finished task
  (`routing/README.md`).
- **Keep always-loaded text short.** Every line of a global instruction file is paid on
  every task. LLM-generated context files lowered task success slightly and raised cost by
  20-23%; hand-written ones gained about 4% and still raised cost. In Codex, a short
  AGENTS.md cut median wall-clock time by 28.6% and output tokens by about 17-20%
  (`docs/research.md`). Anthropic suggests under 200 lines per CLAUDE.md.
- **Few skills.** Only names and descriptions (about 100 tokens each) load at start. The
  listing has a budget: about 1% of the context window in Claude Code (descriptions cut at
  1,536 characters), at most 2% or 8,000 characters in Codex. Overflow truncates silently
  and breaks skill routing (`docs/research.md`).
- **Mind MCP schemas.** One server's full tool schema can cost tens of thousands of tokens
  before work starts; Claude Code's deferred tool loading is reported to cut that by 85%+.
  CLIs cost nothing until used (`docs/ai-agents-expertise.md` 2.5).
- **Subagents for narrow, deep work.** They work in a clean context and return a short
  summary. Multi-agent setups cost about 15x the tokens of a chat, and coding is usually a
  poor fit because it needs shared context (`docs/ai-agents-expertise.md` 2.3 and
  section 1, item 4).
- **Long tasks: one task per session.** Keep a progress file and git commits so a new
  session does not re-investigate (`docs/ai-agents-expertise.md` 2.2). On a usage limit,
  run the `handoff` skill and continue in the fallback tool.
- **Escalate on verification.** Move to a stronger model when tests or a checker fail,
  not on the model's own confidence (`docs/ai-agents-expertise.md` 4.2).
- **Calm instructions.** Emphatic rules ("CRITICAL", "Be THOROUGH") make current models
  over-trigger and add tool calls (`docs/research.md`).
- **Terse-output skills save little.** Caveman cut output tokens 12-23% in independent
  tests, 1-3% of the bill; a plain "be concise" gets most of that (`docs/research.md`).
- **Hooks, not prose, for what must always happen** (`docs/research.md`, `README.md`).

## GitHub Copilot CLI

- **Billing.** Usage-based since 2026-06-01. 1 AI credit = $0.01. Copilot bills per token
  at about the vendors' API prices (`99d0745:docs/manual-work-setup.md`, read 2026-12-08).
  Individual paid plans include 1,500 to 20,000 credits a month (`routing/plans.md`,
  snapshot 2026-11-05).
- **Cached input is cheap.** It is most of an agent's tokens: Copilot Fusion used 8M
  tokens a task, 7M of them cached. GPT-6.2 Sol cached input costs $0.10 per 1M against
  $2.00 fresh (`routing/data/aa-2026-12-08.md`).
- **Effort drives output and reasoning tokens.** GPT-6.2 Sol costs $0.33 a task at low
  and $0.90 at xhigh. Use low for finding code and mechanical edits.
- **Keep `contextTier` unset.** `long_context` raises prices above 272K tokens: input
  doubles, output goes up 1.5x for GPT models (`99d0745:docs/manual-work-setup.md`,
  `routing/data/aa-2026-12-08.md`).
- **See what you spend.** `copilot config footer.showAiUsed true` and
  `footer.showModelEffort true`. `--usage-output-file` writes AI credits per model and
  agent; compare after a week to find the most expensive role.
- **Subagents per role.** Set `subagents.agents.<name>.model` and `.effortLevel` so scout
  and mechanic run at low and only implement runs at xhigh (`routing/copilot.md`).
- **Copilot Fusion only by hand** for hard tasks (`/model`); never the default.
- **Room for instructions.** The work profile raises the instruction budget to 5,000
  tokens because the Copilot plan has room for longer rules (`profiles/work/profile.yaml`).
- `--max-ai-credits` as a per-session spending cap **(unverified: not in any repo
  source; check `copilot --help`)**.
- `/clear` between unrelated tasks to drop the old context **(unverified for Copilot CLI;
  the general rule of a clean context per task is sourced above)**.

## Claude Code

- **Limits, not dollars.** Pro usage is shared across Claude surfaces; Max gives 5x Pro
  per five hours and per week; Ultra gives verified accounts 10x Pro weekly usage with no
  five-hour limit (`v0.2.0:internal/routing/metrics.go`, snapshot 2026-11-05).
- **Sonnet as the default model** to save limit; switch to Opus at medium by hand for hard
  design and review (global instructions, "Model choice").
- **Subagents on cheaper models.** `scout` and `mechanic` run Haiku at medium,
  `implement` Sonnet at high, `review` Opus at medium (`packs/core/agents/`).
- **Effort per model.** `modelSettings` in Claude Code's settings sets one `effortLevel`
  per model id (`profiles/home/claude/model-settings.json`): Opus medium, Sonnet high,
  Haiku medium. Higher efforts are on the never-use list (`routing/claude-code.md`).
- **Context budget** (`checks/budget.mjs`, `v0.2.0:docs/portable-toolkit-design.md`), with
  tokens estimated as bytes/4:

  | Always-loaded part | Budget |
  |---|---|
  | Instruction file (base rules, plus the routing table) | 1,500 tokens (work profile: 5,000 via `context_budget`) |
  | Listed skills | 15 |
  | Skill descriptions | 1,500 tokens |
  | Subagent descriptions | 400 tokens |

  A profile raises a budget in `profile.yaml` under `context_budget:` (keys
  `instructions`, `skill_count`, `skill_tokens`, `agent_tokens`).
- **context-mode plugin** keeps large tool output (logs, test runs, big files, web pages)
  out of the context. Worth it in long sessions with big output; the first short test
  measured no saving (`catalog/context-mode.yaml`).
- **`/loop` is session-scoped**: tasks end with the session, recurring ones expire after
  3 days, at most 50 per session. Use cloud or desktop scheduled tasks for anything
  persistent (`docs/ai-agents-expertise.md` 2.6).
- The skill trigger test (`harness/common.md`, "Check the result") costs a few cents of usage per run; run it by hand, not in CI.

## Codex

- **Three settings, picked per task.** The default (GPT-6.1 Sol, medium) for everyday
  work and implementation; `codex --profile quick` (Sol, low) for finding code and
  mechanical edits; `codex --profile deep` (GPT-6 Astra, max) only for the hardest design
  and debugging (`routing/codex.md`).
- **Allowance.** On ChatGPT Plus, local and cloud tasks share one allowance; estimates per
  five hours run from 5-45 messages on GPT-6 Astra to 350-3,000 on GPT-6 Luna, with
  GPT-6.1 Sol at 15-160. Codex credits per 1M output tokens: 1,250 for Astra, 250 for Sol
  (`v0.2.0:internal/routing/metrics.go`, snapshot 2026-11-05).
- **Context.** Codex defaults to a 500,000-token context with GPT-6.1 Sol on a ChatGPT
  plan. On the API, input above 272,000 tokens costs double (`v0.2.0:internal/routing/metrics.go`).
- **Instruction size.** Codex concatenates `~/.codex/AGENTS.md` and the project files up to
  `project_doc_max_bytes`, 32 KiB by default; a large global file leaves less room for
  project files (`docs/research.md`).

## Gemini (Gemini CLI and Antigravity)

- **One file.** Both read `~/.gemini/GEMINI.md`: the shared instructions without the
  routing table, plus the handoff steps inline (`README.md`).
- **Long documents.** When Claude Code hits a limit, research goes to Gemini first,
  because long documents are what it is good at (`v0.2.0:internal/routing/routing.go`).
- **Quotas.** Check Antigravity for the current model quota and reset time; Google AI Plus
  and the baseline offer only automatic model choice (`v0.2.0:internal/routing/metrics.go`, `v0.2.0:internal/routing/access.go`).
- **Token-heavy models.** On the Coding Agent Index the Gemini 4 models used 14-19M tokens
  a task, against 3M for GPT-6.2 Astra at xhigh; on the Intelligence Index Gemini 4 Neon
  at high wrote 90k output tokens a task against 18k for GPT-6.2 Astra at high
  (`routing/data/aa-2026-12-08.md`). Expect their cost per task to be high for their score.
- Effort settings in Antigravity **(unverified: no repo source says which efforts it
  exposes)**.
