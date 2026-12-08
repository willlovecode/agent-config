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

1. Find the exact model names this Copilot plan offers (`/model` in Copilot CLI, or its
   help). Do not guess names. Map the roles:

   | Role | Model | Effort |
   |---|---|---|
   | Everyday work, implementation | Claude Sonnet 5.5 | high |
   | Hard design, debugging, review | Claude Opus 5.5 | medium |
   | Finding code, mechanical edits | Claude Haiku 5.5 | medium |

   If a model is not offered, take the closest one the plan has and say so. Set effort
   only where Copilot CLI documents a setting for it.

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
   - In the "Model choice" section of the work text, replace the "fill in on day one"
     sentence with the table from step 1, using the exact model names.

3. Custom agents in `%USERPROFILE%\.copilot\agents\<name>.agent.md`, one per file in
   `packs/core/agents/` (`scout`, `implement`, `review`, `mechanic`). For each:
   - Keep `name` and `description` in the frontmatter and the whole body.
   - Turn `tools` into Copilot aliases, in this order, dropping tools with no alias:
     Read → `read`; Grep, Glob → `search`; Edit, Write, MultiEdit, NotebookEdit → `edit`;
     Bash, PowerShell → `execute`; WebFetch, WebSearch → `web`. Written as
     `tools: [read, search]`. No `tools` line in the source: write none (all tools).
   - Drop every other key (`model`, `effort`, `color`, ...).
   - Add `model: <exact name>`: scout and mechanic Haiku, implement Sonnet, review Opus.

4. Set Sonnet as Copilot CLI's default model only if the CLI documents a setting for it;
   otherwise tell me to pick it with `/model`.

Check: start Copilot CLI, ask it which instructions and agents it loaded and which model
each agent uses.
