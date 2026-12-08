# Set up a machine

A brief for the coding agent on the machine being set up (Copilot CLI, Claude Code,
Codex or Gemini CLI). Follow it step by step. Everything here is text files and
per-user installs; nothing needs admin rights or runs a downloaded program.

## Rules
- First write the plan (which harnesses, which files you will create or change, which
  installs) and wait for my OK.
- Before changing an existing file, copy it next to itself with the suffix
  `.before-agent-config`. Never overwrite an existing backup.
- No admin rights, no security, policy, antivirus, execution-policy or network changes.
  If a step needs one, stop and tell me.
- Never print or copy secrets, tokens or passwords. If a file you merge holds one, leave
  that key as it is.
- Merge, do not replace: keep my own content in every file you touch
  (`harness/common.md` has the merge rules).

## 1. Get the repo
Clone it once, or pull if the clone exists:
```bash
git clone https://github.com/willlovecode/agent-config.git ~/Code/agent-config
```
If cloning is not possible, read the files from
`https://raw.githubusercontent.com/willlovecode/agent-config/master/<path>`.

## Coming from agtk
A machine set up by the old Go installer `agtk` may still have its pieces:
- `~/.agtk/`: `bin/agtk.exe`, plus `state.json` and `backups/` (agtk's manifest and
  backups, needed only for agtk's own undo).
- The line `export PATH="$HOME/.agtk/bin:$PATH"` in `~/.bashrc`.
- Hook groups that run `agtk.exe hook git-guard`, in `~/.claude/settings.json` and
  `~/.codex/hooks.json`.
- On Windows, the scheduled tasks "agent-config auto-update" and "agent-config skills
  test". They run scripts this repo no longer has. Looking is fine:
  `Get-ScheduledTask -TaskName "agent-config*"`.

Then, in this order:
1. List what you found in the plan.
2. Replace the hooks with the hook-group rule (the "Git guard" section of
   `harness/claude-code.md` and `harness/codex.md`). Without the `git-guard` item or in
   tier B, only remove agtk's group. Until this is done the hooks still need
   `agtk.exe`: Claude Code's hook fails closed and blocks every shell command without it.
3. Remove the PATH line from `~/.bashrc` (back the file up first).
4. Ask me before unregistering the tasks. It is a system change: show me the command and
   let me run it, for example `Unregister-ScheduledTask -TaskName "agent-config auto-update"
   -Confirm:$false` (PowerShell), and the same for "agent-config skills test".
5. Only after all that, offer to delete `~/.agtk`. Tell me its backups are lost with it,
   so agtk's undo is no longer possible (the `.before-agent-config` copies stay). On my
   yes, print the resolved path and delete that literal path.

## 2. Find out what is there
- OS, and on Windows whether Git for Windows is installed (`harness/common.md`).
- Leftovers of agtk ("Coming from agtk" above).
- Which harnesses are installed: the "Detect" section of each `harness/<name>.md`.
- Which profile fits: `profiles/home` (my own PC), `profiles/work` (company laptop:
  no personal data, no third-party MCP servers, no auto-update) or `profiles/cloud`
  (cloud containers). Ask me if unsure.

## 3. Instructions
For each harness found, build its instructions file as `harness/<name>.md` describes,
from these parts in this order:
1. `base/AGENTS.md`
2. `profiles/<profile>/AGENTS.md`, with its "Model choice" section replaced by the
   routing text that `harness/<name>.md` names for this harness (Gemini gets none)
3. The shell rule from `base/shell-rules.json` for the shell I use there
4. The git-guard text (in `harness/common.md`), when the profile lists the `git-guard` item

## 4. Models and effort
Set the default model, effort and per-agent models from `routing/<harness>.md`. Check
first that the plan offers each model and effort (the harness's model picker); take
the nearest one and tell me where it differs. In a company setup, change models only
where the rules of `harness/common.md` ("Company policy") allow; otherwise keep the
current ones. From `practices/efficiency.md` (settings that save tokens), list the ones
that fit this harness and apply those I approve.

## 5. Agents, skills and guards
- Subagents from `packs/core/agents/`, translated per `harness/<name>.md`.
- Skills: the items listed in `profiles/<profile>/profile.yaml` whose catalog entry
  (`catalog/<id>.yaml`) names this harness and OS, from `packs/<pack>/skills/<id>`.
- Git guard: copy `enforcement/hooks/git-guard.mjs` to
  `~/.config/agent-config/hooks/` and register it as the harness file says. Without
  Node, use the harness's own deny rules (same file says which).

## 6. Terminal (optional)
The terminal look and shell setup are in the separate repo
[terminal-config](https://github.com/willlovecode/terminal-config); follow its
`SETUP.md` if I ask for it.

## 7. Check and report
- Start each harness and ask it which instructions, agents and skills it loaded and
  which model and effort each agent uses.
- Write what you did into `~/.config/agent-config/installed.md`: date, repo commit
  (`git -C ~/Code/agent-config rev-parse --short HEAD`), profile, harnesses, files
  changed, backups made, and anything you skipped. `SYNC.md` reads it next time.
- Tell me the same in a short list.
