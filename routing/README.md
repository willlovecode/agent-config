# Model routing: the method

These files tell an agent on any machine which model and effort to use for which role
in each harness. Read the file for your harness; read this one for how the choices were
made. A scheduled agent refreshes the files from the sources in `sources.md`.

Every table carries the date of the reading it is based on. When you act on a table,
say which reading you used. Before a large round of subagents, or when a new model has
shipped, check whether the reading is still current.

## Roles

| Role | What it covers | Claude Code subagent |
|---|---|---|
| explore | Finding where code, config and prior art live | `scout` |
| routine | Everyday work in the main session | (main session) |
| implement | Implementing from a clear, decided brief; tests, bug fixes | `implement` |
| hard | Hard design, ambiguous multi-file refactors, debugging | (main session, switched by hand) |
| review | Review before commit | `review` |
| mechanical | Renames, moving code, boilerplate, one fix repeated across files | `mechanic` |
| research | Long documents, literature | (main session) |

The old Go code (`v0.2.0:internal/routing/routing.go`) merged routine and implement into one
task ("Implement, tests, bug fixes"); the hand-written tables keep them apart.

## How a model is chosen

1. **Cost per task, not per token.** A cheap-per-token model that needs many more tokens,
   turns or retries costs more per finished task. Example (Artificial Analysis, read
   2026-12-08): Claude Haiku 5.5 is 20x cheaper per token than GPT-6.2 Sol in Copilot,
   but at max it cost $2.25 and 1.3 h per Coding Agent Index task, against $0.33 and
   7.2 min for GPT-6.2 Sol at low, which also scored higher (37 vs 30).
2. **Drop every dominated setting.** A model and effort is dominated when another one
   scores at least as high for no more cost. The auto-update check
   (`v0.2.0:auto-update/check-prompt.md`) uses a tolerance: at least as high a score for at most
   5% more cost. The dropped settings become the harness's "never use" list.
3. **From what is left, take the cheapest setting that scores near the top for the role.**
   On a subscription (Claude Code, Codex on a ChatGPT plan) cost per task is usage limit,
   not dollars; Sonnet is the Claude Code default to save limit, not because it wins.
4. **Prefer a score measured in the harness you will use.** Most published scores run
   each model in its vendor's harness (Claude Code, Codex, Antigravity CLI). The same
   model scores lower elsewhere: GPT-6 Luna (max) scored 26 in Codex, 22 in Claude Code
   and 21 in GitHub Copilot (Artificial Analysis harness comparison, 2026-12-08). Treat a
   vendor-harness score as an upper bound in another harness.
5. **A second opinion is worth more from another vendor.** Review with a model from a
   different vendor than the one that wrote the code, even when a same-vendor model is
   cheaper at the same score.

### Which benchmark counts for which role

| Role | Benchmark | Why |
|---|---|---|
| routine, implement, hard | Artificial Analysis Coding Agent Index; FrontierCode | Agentic work in a harness: tools, many turns |
| review, hard (planning part), research | Artificial Analysis Intelligence Index | Reasoning and judgement without a long tool loop |
| explore, mechanical | Time per task and output speed, then cost | The work is easy; waiting is the cost |

No benchmark is named for research yet; see "Open questions" in the harness files.

## Never-use lists

Each harness file has a list of settings never to use. Each is beaten on score and cost
by a neighbouring setting (another effort of the same model, or another model in the
same harness). The lists come from the reading named next to them and go stale with it.

## When a usage limit is hit

Run the `handoff` skill (it writes `.agent-handoff/latest.md`), then continue in the
fallback tool. The fallback order from the old Go code: GitHub Copilot with the same
model, then Gemini (Antigravity), then Codex (GPT-6.1 Sol); research tries Gemini first.
Only plans the user owns count. Details and the scoring for confirmed models are in
`plans.md`.

## Files

| File | Holds | Based on |
|---|---|---|
| `README.md` | This method | The sources below |
| `claude-code.md` | Claude Code role table, efforts, presets, never-use list, fallbacks | FrontierCode 1.1, read 2026-11-27; Artificial Analysis read 2026-10-11; model data snapshot 2026-11-05 |
| `codex.md` | Codex role table and profiles, never-use list | FrontierCode 1.1, read 2026-11-27; model data snapshot 2026-11-05 |
| `copilot.md` | Copilot CLI role table, dropped models, `copilot config` commands | Artificial Analysis and Copilot prices, read 2026-12-08 |
| `plans.md` | Which plan gives which tool which models; fallback chain | `v0.2.0:internal/routing/access.go`, `v0.2.0:internal/routing/metrics.go` (snapshot 2026-11-05) |
| `sources.md` | Where the data comes from, how to read it, how often it changes | Repo files as read 2026-12-08 |
| `data/aa-2026-12-08.md` | Raw Artificial Analysis and Copilot price reading | Read by hand 2026-12-08 |
