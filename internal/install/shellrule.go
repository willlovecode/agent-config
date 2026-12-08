package install

import (
	"encoding/json"
	"io/fs"
	"runtime"

	"github.com/willlovecode/agent-config/internal/profile"
	"github.com/willlovecode/agent-config/internal/terminal"
)

// ShellRule is the "My shell" instruction section for the shell the user's own commands
// are for: the chosen default shell, else, with the terminal step on, the captured look's
// default. The texts are in assets' base/shell-rules.json; a shell with none gets "".
// term is the captured terminal setup and may be nil.
func ShellRule(assets fs.FS, ans profile.Answers, term fs.FS) string {
	return shellRuleFor(assets, DefaultShell(ans, term))
}

// DefaultShell is the Windows Terminal profile the user's own commands are for, or "".
func DefaultShell(ans profile.Answers, term fs.FS) string {
	if ans.DefaultShell != "" || ans.Terminal != "on" || term == nil {
		return ans.DefaultShell
	}
	var look terminal.WTLook
	if b, err := fs.ReadFile(term, "windows-terminal.json"); err == nil && json.Unmarshal(b, &look) == nil {
		return look.DefaultProfileName
	}
	return ""
}

func shellRuleFor(assets fs.FS, shell string) string {
	var r struct {
		Head, Tail string
		Rules      map[string]string
	}
	b, err := fs.ReadFile(assets, "base/shell-rules.json")
	if err != nil || json.Unmarshal(b, &r) != nil || r.Rules[shell] == "" {
		return ""
	}
	return r.Head + r.Rules[shell] + r.Tail
}

// shellRule is ShellRule for this machine: a Git Bash rule needs Git for Windows, which
// the terminal step cannot install, so without it there is no rule and a follow-up.
func (a *applier) shellRule() string {
	shell := DefaultShell(a.Profile.Answers, a.Terminal)
	if shell == "Git Bash" && runtime.GOOS == "windows" && a.findGitBash() == "" {
		a.followUps = append(a.followUps, "Git for Windows not found, so the instructions name no shell for your own commands; install it and run agtk apply again")
		return ""
	}
	return shellRuleFor(a.Assets, shell)
}
