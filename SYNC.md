# Update a machine

A brief for the coding agent on a machine that was set up with `SETUP.md`. The same
rules apply (plan first, backups, no admin or security changes, merge instead of
replace).

1. Read `~/.config/agent-config/installed.md`: profile, harnesses and the repo commit
   of the last setup or sync. If it is missing, follow `SETUP.md` instead.
2. Pull the repo:
   ```bash
   git -C ~/Code/agent-config pull --ff-only
   ```
3. List what changed since that commit:
   ```bash
   git -C ~/Code/agent-config log --oneline <commit>..HEAD
   git -C ~/Code/agent-config diff --stat <commit>..HEAD
   ```
4. Map each change to what it affects on this machine:
   | Changed in the repo | Update here |
   |---|---|
   | `base/`, `profiles/<profile>/AGENTS.md`, `base/shell-rules.json` | instructions file of every harness |
   | `routing/<harness>.md` | instructions "Model choice" section, default model and effort, per-agent models |
   | `practices/efficiency.md` | the settings it marks as defaults |
   | `packs/`, `catalog/`, `profiles/<profile>/profile.yaml` | agents and skills |
   | `enforcement/hooks/` | the copies in `~/.config/agent-config/hooks/` |
   | `harness/<name>.md` | redo the steps that changed for that harness |
   Ignore changes to `routing/data/`, `docs/`, `update/` and `checks/`: they hold no
   machine settings.
5. Show me the plan (each file and setting you will change, and why), wait for my OK,
   then apply it.
6. Check the result as in `SETUP.md` step 7 and update `installed.md` with the new
   commit and the date.
