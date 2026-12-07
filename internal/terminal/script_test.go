package terminal

import (
	"strconv"
	"strings"
	"testing"
)

const psProfile = `# run a command elevated
function sudo {
    param([string[]] $Command)
    Start-Process pwsh -Verb runAs -ArgumentList ($Command -join ' ')
}

if (Test-Path C:\Users\someone\Code\workspace\scripts\ws.ps1) { . C:\Users\someone\Code\workspace\scripts\ws.ps1 }
$env:GITHUB_TOKEN = "ghp_abcdefghijklmnopqrstuvwxyz123456"
Set-PSReadLineOption -EditMode Emacs
function Get-Star {
    "Vega" + ` + "`" + `
        " is bright"
}
`

func TestSplitScriptMovesWholePersonalBlocksAndDropsSecrets(t *testing.T) {
	common, home, notes := SplitScript("profile.ps1", psProfile, PowerShell, testFilter())
	wantCommon := `# run a command elevated
function sudo {
    param([string[]] $Command)
    Start-Process pwsh -Verb runAs -ArgumentList ($Command -join ' ')
}

Set-PSReadLineOption -EditMode Emacs
`
	if common != wantCommon {
		t.Errorf("common =\n%s\nwant\n%s", common, wantCommon)
	}
	wantHome := `if (Test-Path C:\Users\someone\Code\workspace\scripts\ws.ps1) { . C:\Users\someone\Code\workspace\scripts\ws.ps1 }
function Get-Star {
    "Vega" + ` + "`" + `
        " is bright"
}
`
	if home != wantHome {
		t.Errorf("home =\n%s\nwant\n%s", home, wantHome)
	}
	if strings.Contains(common+home, "ghp_") {
		t.Error("a secret must be stored nowhere")
	}
	var got []string
	for _, n := range notes {
		got = append(got, string(n.Kind)+" @"+itoa(n.Line))
	}
	if strings.Join(got, ", ") != "moved to the home part @7, left out: may hold a secret @8, moved to the home part @10" {
		t.Errorf("notes = %v", got)
	}
}

const bashrc = `export PATH="/c/Users/someone/bin:$PATH"
alias ll='ls -la'
if [ -f ~/.git-prompt.sh ]; then
    . ~/.git-prompt.sh
fi
work() {
    cd /c/Users/someone/Code || return
}
`

func TestSplitScriptKeepsBashBlocksWhole(t *testing.T) {
	common, home, _ := SplitScript(".bashrc", bashrc, Bash, testFilter())
	if common != "alias ll='ls -la'\nif [ -f ~/.git-prompt.sh ]; then\n    . ~/.git-prompt.sh\nfi\n" {
		t.Errorf("common =\n%s", common)
	}
	if home != "export PATH=\"/c/Users/someone/bin:$PATH\"\nwork() {\n    cd /c/Users/someone/Code || return\n}\n" {
		t.Errorf("home =\n%s", home)
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

func TestSplitScriptKeepsABraceOnItsOwnLineWithItsFunction(t *testing.T) {
	text := "function Go-Home\n{\n    Set-Location " + home + "\n}\nSet-Alias g git\n"
	common, got, _ := SplitScript("profile.ps1", text, PowerShell, testFilter())
	if common != "Set-Alias g git\n" || got != "function Go-Home\n{\n    Set-Location "+home+"\n}\n" {
		t.Errorf("common =\n%s\nhome =\n%s", common, got)
	}
}

func TestSplitScriptLeavesNoBlankLinesAtTheEnd(t *testing.T) {
	text := "Set-Alias g git\n\n. " + home + "/x.ps1\n\n"
	common, got, _ := SplitScript("profile.ps1", text, PowerShell, testFilter())
	if common != "Set-Alias g git\n" || got != ". "+home+"/x.ps1\n" {
		t.Errorf("common = %q, home = %q", common, got)
	}
}
