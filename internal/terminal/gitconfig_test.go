package terminal

import (
	"strings"
	"testing"
)

const gitconfig = `[user]
	name = Some One
	email = someone@example.test
[core]
	autocrlf = true
	editor = C:/Users/someone/bin/edit.exe
[alias]
	st = status -sb
	push-it = !git push https://x:ghp_abcdefghijklmnopqrstuvwxyz123456@github.com
[safe]
	directory = *
[windows]
	foo = bar
[diff "lfs"]
	textconv = cat
`

func TestCaptureGitConfigKeepsOnlyKnownSectionsWithoutPersonalLines(t *testing.T) {
	common, home, notes := CaptureGitConfig(".gitconfig", gitconfig, testFilter())
	wantCommon := "[core]\n\tautocrlf = true\n[alias]\n\tst = status -sb\n[diff \"lfs\"]\n\ttextconv = cat\n"
	if common != wantCommon {
		t.Errorf("common =\n%s\nwant\n%s", common, wantCommon)
	}
	if home != "[core]\n\teditor = C:/Users/someone/bin/edit.exe\n" {
		t.Errorf("home =\n%s", home)
	}
	if strings.Contains(common+home, "ghp_") || strings.Contains(common+home, "someone@") {
		t.Error("secrets and the identity must be stored nowhere")
	}
	var got []string
	for _, n := range notes {
		got = append(got, string(n.Kind)+" @"+itoa(n.Line))
	}
	want := "left out: machine-specific @1, moved to the home part @6, left out: may hold a secret @9, " +
		"left out: machine-specific @10, left out: machine-specific @12"
	if strings.Join(got, ", ") != want {
		t.Errorf("notes = %v", got)
	}
}

func TestCaptureGitConfigMovesKeysThatNameThisMachine(t *testing.T) {
	text := "[core]\n\tautocrlf = true\n\tsshCommand = ssh -i ~/.ssh/id_github\n\thooksPath = ~/hooks\n"
	common, home, _ := CaptureGitConfig(".gitconfig", text, testFilter())
	if common != "[core]\n\tautocrlf = true\n" || home != "[core]\n\tsshCommand = ssh -i ~/.ssh/id_github\n\thooksPath = ~/hooks\n" {
		t.Errorf("common =\n%s\nhome =\n%s", common, home)
	}
}
