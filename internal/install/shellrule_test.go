package install

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestInstructionsTellWhichShellMyOwnCommandsAreFor(t *testing.T) {
	cases := []struct {
		name, terminal, shell string
		noGit                 bool     // Git for Windows is not installed
		want                  []string // in every instruction file; nil: no shell rule
	}{
		{"Git Bash", "on", "Git Bash", false, []string{"Git Bash only", "tagged `bash`", "/c/Users/"}},
		{"Windows PowerShell", "on", "Windows PowerShell", false, []string{"Windows PowerShell 5.1 only", "no `&&`", "tagged `powershell`"}},
		{"PowerShell 7", "on", "PowerShell", false, []string{"PowerShell 7 only", "tagged `powershell`"}},
		{"Command Prompt", "on", "Command Prompt", false, []string{"Command Prompt (cmd.exe) only", "`%KEY%`"}},
		{"the look's default when none is chosen", "on", "", false, []string{"Git Bash only"}},
		{"a chosen shell without the terminal step", "", "Git Bash", false, []string{"Git Bash only"}},
		{"neither", "", "", false, nil},
		{"a profile agtk has no rule for", "on", "Ubuntu", false, nil},
		{"Git Bash without Git for Windows", "on", "Git Bash", true, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			o, _ := terminalSetup(t, "company")
			o.Profile.Answers.Tools = []string{"claude_code", "codex", "gemini", "copilot"}
			o.Profile.Answers.Terminal, o.Profile.Answers.DefaultShell = c.terminal, c.shell
			if c.noGit && runtime.GOOS != "windows" {
				t.Skip("Git for Windows is looked for on Windows only")
			}
			o.ProgramFiles = t.TempDir()
			if !c.noGit {
				writeTest(t, filepath.Join(o.ProgramFiles, "Git", "bin", "bash.exe"), "")
			}
			if err := Apply(o); err != nil {
				t.Fatal(err)
			}
			for _, f := range []string{".claude/CLAUDE.md", ".codex/AGENTS.md", ".gemini/GEMINI.md", ".copilot/instructions/agtk.instructions.md"} {
				b, err := os.ReadFile(filepath.Join(o.Home, filepath.FromSlash(f)))
				if err != nil {
					t.Fatal(err)
				}
				text := string(b)
				n := strings.Count(text, "Commands I run myself")
				if c.want == nil {
					if n != 0 {
						t.Errorf("~/%s must have no shell rule:\n%s", f, text)
					}
					continue
				}
				if n != 1 {
					t.Errorf("~/%s must have the shell rule once, has it %d times", f, n)
				}
				for _, w := range c.want {
					if !strings.Contains(text, w) {
						t.Errorf("~/%s lacks %q", f, w)
					}
				}
			}
		})
	}
}
