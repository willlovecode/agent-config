package install

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// tool is one entry of terminal/tools.json, the programs the shared shell setup uses.
type tool struct {
	Name   string `json:"name"`   // the program, as found on PATH
	Winget string `json:"winget"` // its winget package id
	For    string `json:"for"`    // what the setup uses it for, for the done screen
}

// terminalTools installs each tool of terminal/tools.json that is missing, for this
// user with winget, so no admin is needed. When winget is missing, blocked or fails,
// apply carries on and the done screen gives the command. Undo cannot uninstall; the
// backup lists the installs.
func (a *applier) terminalTools() error {
	if runtime.GOOS != "windows" {
		return nil
	}
	b, err := fs.ReadFile(a.Terminal, "tools.json")
	if err != nil {
		return nil // no tool list captured
	}
	var tools []tool
	if err := json.Unmarshal(b, &tools); err != nil {
		return fmt.Errorf("terminal/tools.json: %w", err)
	}
	_, werr := exec.LookPath("winget")
	for _, t := range tools {
		if a.hasTool(t) {
			continue
		}
		args := []string{"install", "--id", t.Winget, "-e", "--source", "winget", "--scope", "user",
			"--accept-source-agreements", "--accept-package-agreements", "--disable-interactivity"}
		todo := fmt.Sprintf("install %s (%s): winget %s", t.Name, t.For, strings.Join(args[:8], " "))
		if werr != nil || a.SkipTools {
			a.followUps = append(a.followUps, todo)
			continue
		}
		if a.DryRun {
			if err := a.change("winget", args...); err != nil {
				return err
			}
			a.say("  Terminal: would install %s (%s)", t.Name, t.For)
			continue
		}
		// Not a.change: a failed install changed nothing, so it must not enter the
		// backup, or a rerun that only fails again would keep an empty backup for undo.
		out, _, err := a.run("winget", args...)
		if err != nil {
			a.followUps = append(a.followUps, fmt.Sprintf("%s (winget: %s)", todo, lastLine(out, err)))
			continue
		}
		if err := a.s.external("winget " + strings.Join(args, " ")); err != nil {
			return err
		}
		a.say("  Terminal: installed %s (%s)", t.Name, t.For)
	}
	return nil
}

// lastLine is the last line winget printed, its reason for a failure, or err when it
// printed nothing. Progress output overwrites itself with \r, so only the text after the
// last \r of a line counts.
func lastLine(out string, err error) string {
	lines := strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		l := lines[i]
		if j := strings.LastIndex(l, "\r"); j >= 0 {
			l = l[j+1:]
		}
		if l = strings.TrimSpace(l); l != "" {
			return l
		}
	}
	return err.Error()
}

// hasTool reports whether t is on PATH or in winget's per-user package folder, where a
// new install sits before a new shell has the changed PATH.
func (a *applier) hasTool(t tool) bool {
	if _, err := exec.LookPath(t.Name); err == nil {
		return true
	}
	if a.LocalAppData == "" {
		return false
	}
	found, _ := filepath.Glob(filepath.Join(a.LocalAppData, "Microsoft", "WinGet", "Packages",
		t.Winget+"_*", t.Name+".exe"))
	return len(found) > 0
}
