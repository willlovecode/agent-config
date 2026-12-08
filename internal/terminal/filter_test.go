package terminal

import (
	"reflect"
	"testing"
)

const sshConfig = `# home machines
Host windesk desk
    HostName 192.0.2.10
    User someone
Host *.example.test !bastion
    ProxyJump bastion
Match host oracle
    User ubuntu
`

const projectsMd = `# Projects

| Project | Repo | What it is | Status |
| --- | --- | --- | --- |
| infoStacker | infoStacker (private) | Knowledge vault | active |
| vs | vs | Two letters | parked |
| ` + "`leseliste`" + ` | leseliste | Reading list | active |

## Forks

| Project | Upstream |
| --- | --- |
| tbz | someone/tbz |
`

func TestSSHHostsAndProjectNamesAreRead(t *testing.T) {
	if got := SSHHosts(sshConfig); !reflect.DeepEqual(got, []string{"windesk", "desk"}) {
		t.Errorf("hosts = %v", got)
	}
	if got := ProjectNames(projectsMd); !reflect.DeepEqual(got, []string{"infoStacker", "vs", "leseliste", "tbz"}) {
		t.Errorf("projects = %v", got)
	}
}

func TestSSHHostsAndProjectNamesMoveABlockHome(t *testing.T) {
	f := testFilter()
	f.AddNames("ssh host", SSHHosts(sshConfig))
	f.AddNames("project name", ProjectNames(projectsMd))
	text := "alias d='ssh windesk'\nfunction rl { Set-Location ~/Code/leseliste }\nSet-Alias code-vs 'vs code'\nSet-Alias g git\n"
	common, home, notes := SplitScript("profile.ps1", text, PowerShell, f)
	if common != "Set-Alias code-vs 'vs code'\nSet-Alias g git\n" {
		t.Errorf("common =\n%s", common)
	}
	if home != "alias d='ssh windesk'\nfunction rl { Set-Location ~/Code/leseliste }\n" {
		t.Errorf("home =\n%s", home)
	}
	if len(notes) != 2 || notes[0].Why != "ssh host" || notes[1].Why != "project name" {
		t.Errorf("notes = %+v", notes)
	}
}

func TestHomeOnlyRulesMoveTheirBlocksHome(t *testing.T) {
	rules := ReadRules("# blocks a work machine does not get\n\n  " + `\bfunction\s+sudo\b` + "  \n")
	if !reflect.DeepEqual(rules, []string{`\bfunction\s+sudo\b`}) {
		t.Fatalf("rules = %q", rules)
	}
	f := NewFilter(home, rules)
	common, got, _ := SplitScript("profile.ps1", "function sudo {\n  Start-Process pwsh -Verb runAs\n}\nSet-Alias g git\n", PowerShell, f)
	if common != "Set-Alias g git\n" || got != "function sudo {\n  Start-Process pwsh -Verb runAs\n}\n" {
		t.Errorf("common = %q, home = %q", common, got)
	}
}
