# Manual work setup (for an agent on a machine where agtk.exe cannot run)

This brief is for a coding agent (Copilot CLI) on a company laptop where security policy
blocks `agtk.exe`, for example a Defender attack surface reduction rule that stops
unsigned, rarely seen programs. It sets up by hand two parts of what `agtk apply
--profile profiles/work` would do: the terminal look and the model routing for Copilot
CLI. Everything here is text files plus per-user `winget` installs; nothing needs admin.

Source of every file below: `https://raw.githubusercontent.com/willlovecode/agent-config/master/<path>`
(fetch with your web tool or `Invoke-RestMethod`).

## Rules for the agent

- Show the plan and every file you will write or change, then wait for my OK.
- Before changing an existing file, copy it next to itself as `<name>.before-manual-setup`.
- Write only under my user profile. Do not run anything as admin, do not change security
  settings, Defender, AppLocker or execution policy, and do not run downloaded `.exe` files
  yourself; winget installs are the only programs added.
- No company data goes into these files or leaves the machine.
- At the end, list what you did, what failed, and what I must do by hand.

## Part 1: terminal look (Git Bash in Windows Terminal)

Needs Git for Windows: `bin\bash.exe` under `%ProgramFiles%\Git` or
`%LOCALAPPDATA%\Programs\Git`. MSYS2's bash does not work for this (the prompt file is
loaded through Git for Windows' own `/etc/bash.bashrc`). If Git for Windows is missing,
stop Part 1 and tell me.

1. Copy three files (create folders as needed; LF line endings, no BOM):

   | Source path | Destination |
   |---|---|
   | `terminal/bash/lean.bashrc` | `%USERPROFILE%\.config\bash\lean.bashrc` |
   | `terminal/bash/git-prompt.sh` | `%USERPROFILE%\.config\git\git-prompt.sh` |
   | `terminal/starship/bash.toml` | `%USERPROFILE%\.config\starship\bash.toml` |

2. Install the tools from `terminal/tools.json` for this user, one at a time:
   `winget install --id <winget id> -e --source winget --scope user --accept-source-agreements --accept-package-agreements --disable-interactivity`.
   If winget is missing or an install fails, report winget's last line and go on: the
   shell starts without them (plain prompt, no fzf keys).

3. Windows Terminal settings: `%LOCALAPPDATA%\Packages\Microsoft.WindowsTerminal_8wekyb3d8bbwe\LocalState\settings.json`
   (the file may contain `//` comments; keep them). Merge, never replace; the machine's
   own profiles stay. Take the look from `terminal/windows-terminal.json`, which is
   agtk's own format:
   - `defaults`: set each key in `profiles.defaults`, key by key.
   - `schemes`, `themes`: add each, replacing one with the same `name`.
   - `actions`: add each, replacing one with the same `id`; `keybindings` likewise by `id`.
   - `globals`: set each as a top-level key.
   - Add a profile (or update an existing one named "Git Bash"):
     ```json
     {
       "guid": "{5b1c3d2e-7a41-4f0e-9c6d-2e8f1a7b4c10}",
       "name": "Git Bash",
       "commandline": "\"<Git folder>\\bin\\bash.exe\" --rcfile ~/.config/bash/lean.bashrc -i",
       "icon": "<Git folder>\\mingw64\\share\\git\\git-for-windows.ico",
       "startingDirectory": "%USERPROFILE%"
     }
     ```
     `<Git folder>` is the folder found above. Use `bin\bash.exe`, never `usr\bin\bash.exe`.
     Newer Git for Windows keeps the icon under `ucrt64\` instead of `mingw64\`: use the
     one that exists.
   - Set `defaultProfile` to that guid.

4. Font: `terminal/fonts.json` names the font and where to get it. Do not install it
   yourself; tell me the link, and that Windows installs it for my user only when I
   right-click each `.ttf` and choose "Install" (not "Install for all users").

Check: open a new Windows Terminal tab. Git Bash should start in well under a second with
the starship prompt; `Ctrl+R` opens fzf history search when fzf is installed.

## Part 2: model routing for Copilot CLI

1. The roles. Chosen from the Artificial Analysis Coding Agent Index and Intelligence
   Index, read 2026-12-08, against Copilot's usage-based token prices:

   | Role | Model (id) | Effort | Why |
   |---|---|---|---|
   | Everyday work, implementation | GPT-6.2 Sol (`gpt-6.2-sol`) | xhigh | Agent index 50 at $0.90 a task; Sonnet 5.5 at medium scores 31 vs 56 on the Intelligence Index for more money |
   | Finding code, mechanical edits | GPT-6.2 Sol (`gpt-6.2-sol`) | low | Fastest in the field (7 min a task); beats Haiku 5.5 at max on score, cost and time |
   | Review before commit | Gemini 4 Neon (`gemini-4-neon`) | high | Intelligence 60; a second opinion from another vendor than the code's |
   | Hard design and debugging | Copilot Fusion, tier Max (`auto`) | – | Top agent score (60), the only one measured inside Copilot; a third of Opus' cost |

   Every Claude model, at every effort, costs more for the same score than a GPT-6.2 model,
   so none has a role. Check with `/model` (left and right arrows step through a model's
   efforts) that GPT-6.2 Sol offers low and xhigh and Gemini 4 Neon offers high; if not,
   take the nearest level and say so.

   Cost: Copilot bills per token at about the vendors' API prices (1 AI credit = $0.01).
   Cached input makes up most of an agent's tokens and is cheap; output and reasoning are
   what effort drives up. Keep `contextTier` unset: `long_context` doubles the price above
   272K tokens.

2. Instructions file `%USERPROFILE%\.copilot\instructions\agtk.instructions.md`:
   - First line block: `---`, `applyTo: "**"`, `---`.
   - Then, separated by one blank line each: `base/AGENTS.md`, `profiles/work/AGENTS.md`,
     the shell section built from `base/shell-rules.json` (`head` + `rules["Git Bash"]` +
     `tail`; use the rule of the shell Windows Terminal now opens by default, none if Part 1
     was skipped and no rule fits), and this guard:
     ```
     ## Git guard
     Never run `git push`, `git reset --hard` or `git clean` (a dry run such as `git clean -n` is fine). When one of them is needed, say so and let me run it.
     ```
   - In the "Model choice" section of the work text, replace the whole paragraph (it
     names the Claude aliases) with the Role, Model and Effort columns of the table in
     step 1.

3. Custom agents in `%USERPROFILE%\.copilot\agents\<name>.agent.md`, one per file in
   `packs/core/agents/` (`scout`, `implement`, `review`, `mechanic`). For each:
   - Keep `name` and `description` in the frontmatter and the whole body.
   - Turn `tools` into Copilot aliases, in this order, dropping tools with no alias:
     Read → `read`; Grep, Glob → `search`; Edit, Write, MultiEdit, NotebookEdit → `edit`;
     Bash, PowerShell → `execute`; WebFetch, WebSearch → `web`. Written as
     `tools: [read, search]`. No `tools` line in the source: write none (all tools).
   - Drop every other key (`model`, `effort`, `color`, ...); step 4 sets model and effort.

4. Settings, through `copilot config` (dot notation for nested keys):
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
   If `copilot config` refuses a `subagents.agents...` key, set the same values in
   `/subagents`; if that does not list the custom agents, put `model:` into each agent
   file instead and tell me the effort could not be set. For hard tasks I switch the
   session to Copilot Fusion with `/model`; do not make it the default.

Check: start Copilot CLI, ask it which instructions and agents it loaded and which model
and effort each agent uses; `copilot config --list` shows the settings. After a week of
work, compare the AI credits per session (`--usage-output-file` writes them per model and
agent) and tell me which role costs most.
