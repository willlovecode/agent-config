# agtk work toolkit: design

Status: draft, 2026-12-07. Nothing here is built yet.

The work laptop has a Copilot license with a large token budget and several agents.
The goal is one run of agtk that makes it feel like the home PC: the same terminal
look and shells, the same agent rules and roles, tuned to the work actually done
there. Three additions to agtk do that:

1. `agtk analyze`: find out what kind of work the machine is used for, using
   Copilot CLI with Claude Sonnet 5.5 at high effort, before the wizard asks anything.
2. A terminal module: Windows Terminal, PowerShell and Git Bash profiles, prompt and
   fonts, captured at home and applied at work.
3. Copilot CLI as a fourth target tool, next to Claude Code, Codex and Gemini.

Plus one change to the checks: per-profile budgets, with up to 5,000 tokens of
always-loaded instructions for the work profile.

Everything in `docs/portable-toolkit-design.md` still holds: no personal data in the
work profile, tiers A/B/C when the machine is locked down, the work zip for machines
that can't clone this repo, and the company policy in `docs/wizard-design.md`.

## Flow on the work laptop

```
agtk analyze          ->  %APPDATA%\agtk\analysis.json  (facts + Copilot's reading)
agtk wizard           ->  answers pre-filled from analysis.json, you confirm or change
  Terminal stage      ->  new: profiles, prompt, fonts, default shell
  Models stage        ->  Copilot CLI offered and pre-selected when found on PATH
agtk apply            ->  writes files with backups; agtk undo restores them
```

`agtk wizard` reads `analysis.json` when it holds a model's reading no older than 30
days. It does not run `analyze` itself, so the wizard never spends Copilot usage
unasked. Without a reading the wizard asks today's questions with no pre-fill.

## 1. agtk analyze

Two steps, so the expensive one stays small.

**Step 1, facts (local, no model, seconds).** Plain Go, read-only:

- Code folders: the usual roots (`~\Code`, `~\source\repos`, `~\IdeaProjects`,
  `~\git`, plus any given with `--root`). For each git repo: languages by file count,
  build files (`pom.xml`, `build.gradle*`, `package.json`, `*.csproj`,
  `pyproject.toml`, `Dockerfile`, Helm/k8s, Terraform), test frameworks, CI files.
- Your own commits in the last 180 days (author = `git config user.email` of that
  repo): which file types and folders change, commit count per repo, words in
  messages (fix, migrate, test, refactor, review).
- Installed tools: JDKs and their versions, Maven/Gradle, Node, Python, .NET, Docker,
  kubectl, az/aws/gcloud, IDEs, the shells present, Copilot CLI, Claude Code, Codex.
- Terminal state: Windows Terminal installed or not, current default profile,
  PowerShell 5.1 vs 7, Git Bash, WSL distributions.

Output: `facts` in `analysis.json`. No file contents leave the machine in this step.

**Step 2, reading (Copilot CLI, fixed model).** Built (`internal/analyze/read.go`). After
showing what would be sent and asking y/N (`--yes` skips the question, `--facts-only`
skips the step; outside a terminal nothing is sent without `--yes`), agtk pipes one
prompt into Copilot CLI:

```
copilot --model claude-sonnet-5.5 --silent --available-tools=   < prompt on stdin
```

- Model: always `claude-sonnet-5.5` (`--model` overrides, for a different ID spelling).
  A failed run, such as a model the account lacks, is reported and not retried with
  this or any other model; the facts stay saved.
- Effort: Copilot CLI documents no effort flag or settings key, so the run uses the
  model's default and `analysis.json` records "model default".
- Tools: none (`--available-tools=`). Instead of letting the model open files, agtk
  picks the excerpts itself: README and root build files of the 8 repos with the most
  own commits, 2,000 bytes a file, 40,000 in all, lines that look like credentials
  removed. The prompt carries repo names, never local paths. Stdin, not `-p`, because
  the prompt (about 40 KB on the home PC) is longer than a Windows command line.
- Runs from the temp folder.

Copilot's answer must be one JSON object (fenced is fine), or agtk retries once, saying
what was wrong, and then keeps facts only. Values outside the wizard's options are
dropped. Shape:

```jsonc
{
  "work":       ["legacy_migration", "testing", ...],   // wizard "work" values
  "stacks":     ["java", ...],                          // wizard "stacks" values
  "frameworks": ["spring_boot", ...],                   // wizard "frameworks" values
  "evidence":   { "<value>": "one line: why, which repo or file" },
  "terminal":   { "default_shell": "pwsh|powershell|bash|wsl", "notes": "..." },
  "packs":      ["core", "java", ...],                  // suggested packs
  "rules":      ["short rule the work AGENTS.md should carry", ...]
}
```

The wizard pre-selects `work`, `stacks` and `frameworks` from the reading and shows the
`evidence` as the option's note ("analysis: ..."), so a pre-selected choice says why. A
loaded profile's own answers win. Suggested `rules` are only printed by `agtk analyze`
for now; an editable list on the Review screen is still to build, and none is applied
unconfirmed.

Data note: step 2 sends facts and file excerpts to Copilot, the company's licensed
service. That is the same path as any Copilot session, but it is still code leaving the
laptop, so `agtk analyze` always asks first.

## 2. Terminal module

**At home: `agtk terminal capture`.** Built (`internal/terminal`). Reads the current
setup into `terminal/` in this repo, for review before commit. Each common file may have
a home part (`*.home`, `windows-terminal.home.json`), written to `--home-out`: by default
`terminal-home/` in the private `workspace` repo, with the same layout. `.gitignore`
keeps home parts out of this repo in case `--home-out ""` puts them next to the common
part. A rerun writes the same bytes and removes files it no longer writes, and any home
part left in the common folder.

| Source | Stored as | Notes |
|---|---|---|
| Windows Terminal `settings.json` | `terminal/windows-terminal.json` | agtk's own format: default profile by name, `profiles.defaults`, color schemes, themes, actions/keybindings and global look; not the profile list, GUIDs, `startupActions`, `newTabMenu` or `initialPosition`. `elevate` in the defaults goes to the home part (`defaults`), so a work machine does not run every tab, and the agents in it, as admin; personal values go there too (`moved`, by where they came from) |
| PowerShell profiles (5.1 and 7, this host and all hosts) | `terminal/powershell/<WindowsPowerShell\|PowerShell>/<file>` | Split by top-level block: a function, an `if` or a continued command moves whole, with the comment lines above it |
| Git Bash `~/.bashrc`, `~/.bash_profile`, `~/.inputrc` | `terminal/bash/` | Same split; `if/fi`, `case/esac`, `do/done` and braces keep a block together |
| Lean Git Bash: `~/.config/bash/lean.bashrc`, `~/.config/git/git-prompt.sh`, `~/.config/starship/bash.toml` | `terminal/bash/lean.bashrc`, `terminal/bash/git-prompt.sh`, `terminal/starship/bash.toml` | Same split. The lean start skips Git for Windows' login profile (94 ms instead of 374 ms to a shell, measured 2026-12-08); git-prompt.sh is Git for Windows' own override point and loads starship (cached, one process per prompt) and fzf |
| zsh in WSL Ubuntu (`.zshrc`, prompt theme, plugin list) | not built | zsh is the login shell there, but the WSL home holds no zsh config since 2026-11-13; nothing to capture until one exists again |
| Font in use | `terminal/fonts.json` | Name and download source only (MesloLGS NF, Nerd Fonts, Cascadia known); no font files |
| `~/.gitconfig` | `terminal/git/.gitconfig` | Known behaviour sections only (core, alias, diff, merge, pull, push, ...); `[user]`, `[credential]`, `[include*]`, `[safe]` and unknown sections are listed and left out; `sshCommand`, `hooksPath` and `askpass` go to the home part |

The personal-data filter matches the home folder (Windows, slash, Git Bash and
JSON-escaped spellings), the user name, e-mail addresses, the global git name and
e-mail, the host aliases in `~/.ssh/config`, the project names in the workspace's
`projects.md` (`--projects`; names under 3 letters such as `vs` are skipped), and
`--marker` regexps (pass the `build-work-kit.ps1` list), and the regexps in
`terminal/home-only.txt`, read on every run, for blocks that are not personal but that
work machines should not get (now: the `sudo` function). Hits move to the home part and
are listed. A block or line that looks like a secret is stored nowhere and listed by
file and line only. The lines apply added to a file (from the `# added by agtk` marker to
the line naming the agtk copy) are left out, so a recapture never loads a copy from itself.

Two layers: every machine, work ones included, gets the common part (the terminal
config); a private device also gets the home part. The layers are separated by repo,
not by branch or fork: a clone fetches every branch and a fork copies them all, so only
a repo that is never cloned on a work machine (`workspace`, private) keeps the home part
off it.

**On any machine: Terminal stage in the wizard, then `agtk apply`.** Built
(`internal/install/terminal.go`, stage between Models and Items). Two questions:
set up the terminal (default yes; a profile saved before this stage loads as no), and
which Windows Terminal profile opens by default (from the analysis, else Git Bash when
git is found, else Windows PowerShell). Saved as `answers.terminal` and
`answers.default_shell`. The common part is embedded in the binary; the home part is
read from `~/Code/workspace/terminal-home` only when `answers.use` is personal.

- Windows Terminal: merge, never replace. The machine's own profiles stay; defaults
  and globals are set key by key, schemes and themes replaced by name, actions and
  keybindings by id. The default profile is set by name; when the machine has no such
  profile it stays as it was and the done screen says so. Comments in `settings.json`
  are lost on the first write (the backup keeps them).
- PowerShell, Bash and git: the captured file goes to `~/.agtk/terminal/...` and the
  machine's own file gets one line that loads it (`. "$HOME\.agtk\..."`,
  `[ -f ~/.agtk/... ] && . ~/.agtk/...`, `$include` in `.inputrc`, `[include]` in
  `.gitconfig`), once; a rerun adds nothing. The PowerShell profile is found where
  Windows says Documents is (OneDrive on many company machines), but only if that lies
  under the home being set up, so a run with a scratch home never touches the real one.
  The lean Git Bash files are loaded from `~/.config/bash/lean.bashrc` and
  `~/.config/git/git-prompt.sh`; starship's config is only copied (git-prompt.sh finds
  it next to itself). No line is added where the own file already holds the captured
  text, which is the machine it was captured on.
- Git Bash profile: when the lean start was captured, the profile named Git Bash starts
  `bash.exe --rcfile ~/.config/bash/lean.bashrc -i`, keeping its own bash.exe; without
  such a profile apply adds one when Git for Windows is in Program Files or in
  `%LOCALAPPDATA%ProgramsGit`, else the done screen says so. starship and fzf are
  optional: the files skip them when they are not installed. Known gap: if Git for Windows' own
  Terminal profile has not been written to settings.json yet (Terminal not started since
  Git was installed), Terminal later shows two Git Bash profiles.
- Tools: `terminal/tools.json` is the shared tool list (hand-written, capture leaves it
  alone; now starship and fzf, each with its winget id). A tool neither on PATH nor in
  winget's per-user package folder is installed with `winget install --id <id> -e
  --source winget --scope user`, so no admin (for starship winget then takes the
  portable zip, not the machine-wide MSI). When winget is missing, blocked or fails,
  apply carries on and the done screen gives the command with winget's last line as
  the reason. Undo cannot uninstall; the backup lists only the installs that worked.
- Font: not installed; the done screen lists it with its download source.
- Undo restores every changed file and removes the created ones, through the usual
  backup.
- Shell rule: the instructions of every tool get a "My shell" section for commands the
  user runs, from `answers.default_shell`, else (terminal step on) the look's default
  profile: Git Bash, Windows PowerShell, PowerShell 7 or Command Prompt; another shell
  gets none. It also works without the terminal step, so the home profile carries
  `default_shell: Git Bash` and no longer writes the rule by hand. The texts are in
  `base/shell-rules.json`, read by apply, `agtk check` and `checks/budget.mjs`, so the
  budgets count the rule. On Windows a Git Bash rule needs Git for Windows; without it
  there is no rule and the done screen says so. The wizard keeps a loaded shell with the
  terminal off, but drops it when the user turns the terminal off. The `install.ps1`
  fallback does not generate it.

Tier behaviour: Tier A and B apply all of it that the machine allows; Tier C ships the
`terminal/` common parts inside the work zip, applied by its agtk.exe or, where that is
blocked, copied by hand as its README says.

## 3. Copilot CLI as a target tool

Built. New `copilot` option in the Models stage, pre-selected when `copilot` is on
PATH (VS Code's `copilot` install shim does not count). What agtk writes, all user-level:

| Piece | Location |
|---|---|
| Base + work rules | `~/.copilot/instructions/agtk.instructions.md` (`applyTo: "**"`, no routing table) |
| Subagents (scout, implement, review, mechanic) | `~/.copilot/agents/<name>.agent.md`: Claude tools mapped to Copilot aliases (Read→read, Grep/Glob→search, Edit/Write→edit, Bash→execute), `model` from routing when Copilot models are confirmed |
| Skills from the chosen packs | `~/.copilot/skills/<id>`, linked to `~/.agents/skills` when Codex also gets them |
| Git guard | A rule in the instructions. Copilot's `preToolUse` input is not documented, so no hook yet |
| Settings | Untouched: no documented default-model key, and unknown keys warn at startup |

Not yet for Copilot: project-scoped skills (where Copilot reads a repository's skills is
not confirmed) and Stop checks.

Model routing for the work profile, all through the Copilot plan:

| Task | Copilot model |
|---|---|
| Analysis (`agtk analyze`) | Claude Sonnet 5.5, high (fixed) |
| Everyday work, implementation | Claude Sonnet 5.5, high |
| Hard design, debugging, review | Claude Opus 5.5, medium |
| Finding code, mechanical edits | Claude Haiku 5.5, medium |

Exact Copilot model IDs are read from the installed CLI on day one and confirmed in the
wizard, as for any plan today. Claude Code and Codex on the work laptop keep the
gateway mapping from the portable-toolkit design if they are present at all.

## 4. Budgets per profile

Built. The limits are per profile, set in `profile.yaml` (`profile.Limits` in Go,
`limits()` in `checks/budget.mjs`); a key left out keeps the default:

```yaml
context_budget:
  instructions: 5000   # also skill_count, skill_tokens, agent_tokens
```

- work: instructions up to 5,000 tokens; skill and subagent budgets unchanged
  (15 skills, 1,500 tokens of descriptions, 400 tokens of subagent descriptions).
- home and cloud: unchanged at 1,500.
- `agtk check`, `checks/budget.mjs` and the wizard's usage line use the profile's
  numbers; the wizard keeps a loaded profile's `context_budget` when it saves. The check still fails above budget; the point is a larger
  ceiling, not none, because very long instruction files are followed less reliably.

## Build order

1. Per-profile budgets (small, unblocks writing a longer work AGENTS.md). **Built.**
2. `agtk analyze` step 1 (facts) with tests on fixture repos. **Built** (`internal/analyze`,
   `agtk analyze`); on the home PC: 41 repos in about 4 seconds.
3. Copilot CLI target: instructions, agents, skills. **Built**; the work profile now
   includes `copilot`.
4. `agtk analyze` step 2 via Copilot, wired into the wizard pre-fill. **Built**; checked
   with a stand-in `copilot`, not yet against the real CLI. Rules on the Review screen
   still open.
5. `agtk terminal capture` at home, then review what it captured. **Built**; the first
   capture is in `terminal/`, not committed until reviewed.
6. Terminal stage and apply, with undo: the common part on every machine, plus the home
   part from `workspace/terminal-home` when the wizard is told this is a private device.
   **Built**; checked in a scratch home with company settings (apply, rerun, undo).
   6b. The lean Git Bash (start file, prompt, starship config) in capture and apply, and
   the Git Bash profile pointed at it, and the tools in `terminal/tools.json` installed
   per user with winget. **Built**; same scratch-home check, plus the lean shell started
   there.
7. Work zip: add Copilot files and `terminal/` common parts; rerun the personal-marker check.
   **Built**: the zip carries agtk.exe (windows/amd64, which embeds Copilot files and the
   `terminal/` common part) and the work profile, now with `terminal: on`; `install.ps1`
   stays as the fallback, with `terminal/` as loose files and a README saying where to copy
   them. The marker check also covers every source agtk.exe embeds. CI installs the work
   profile from the unpacked zip into a scratch home and undoes it. Accepted on 2026-12-08:
   the exe is the same as the public release, so it embeds every pack (all public
   third-party skills) and the module path, though the work profile installs only core.

Each step ends with `agtk check` and the Go tests green.

## Open questions (defaults if unanswered)

- Copilot in VS Code too, or only the CLI? Default: CLI only; VS Code reads
  repo-level files, which stay the projects' business.
- Which repos may `analyze` read at work? Default: every git repo under the roots,
  with a list to untick on the System screen before step 2.
- Prompt tool at home: whichever `capture` finds; if none, no prompt tool is added.
- Should the analysis rerun on a schedule? Default: no; rerun with `agtk analyze`
  when the work changes.
