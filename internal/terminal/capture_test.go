package terminal

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readTree(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			b, _ := os.ReadFile(path)
			rel, _ := filepath.Rel(root, path)
			files[filepath.ToSlash(rel)] = string(b)
		}
		return nil
	})
	return files
}

func TestCaptureWritesTheCommonAndHomePartsAndRerunsTheSame(t *testing.T) {
	home := t.TempDir()
	write(t, filepath.Join(home, "Documents", "WindowsPowerShell", "Microsoft.PowerShell_profile.ps1"),
		"Set-Alias g git\n. "+filepath.Join(home, "x.ps1")+"\n")
	write(t, filepath.Join(home, ".bashrc"), "alias ll='ls -la'\nexport TOKEN=abc\n")
	write(t, filepath.Join(home, ".gitconfig"), "[user]\n\tname = X\n[alias]\n\tst = status\n")
	wt := filepath.Join(home, "wt", "settings.json")
	write(t, wt, `{"profiles": {"defaults": {"font": {"face": "MesloLGS NF"}}, "list": []}, "theme": "dark", // comment
}`)
	out := filepath.Join(t.TempDir(), "terminal")
	o := Options{Home: home, WTSettings: wt, Out: out, Filter: NewFilter(home, nil)}

	report, err := Capture(o)
	if err != nil {
		t.Fatal(err)
	}
	got := readTree(t, out)
	var names []string
	for name := range got {
		names = append(names, name)
	}
	want := []string{
		"bash/.bashrc",
		"fonts.json",
		"git/.gitconfig",
		"powershell/WindowsPowerShell/Microsoft.PowerShell_profile.ps1",
		"powershell/WindowsPowerShell/Microsoft.PowerShell_profile.ps1.home",
		"windows-terminal.json",
	}
	if !reflect.DeepEqual(sorted(names), want) || !reflect.DeepEqual(report.Files, want) {
		t.Fatalf("files = %v, report = %v, want %v", sorted(names), report.Files, want)
	}
	if got["bash/.bashrc"] != "alias ll='ls -la'\n" || got["git/.gitconfig"] != "[alias]\n\tst = status\n" {
		t.Errorf("bashrc = %q, gitconfig = %q", got["bash/.bashrc"], got["git/.gitconfig"])
	}
	if !strings.Contains(got["fonts.json"], `"MesloLGS NF"`) || !strings.Contains(got["fonts.json"], "romkatv/powerlevel10k-media") {
		t.Errorf("fonts.json = %s", got["fonts.json"])
	}
	if !strings.Contains(got["windows-terminal.json"], `"theme": "dark"`) {
		t.Errorf("windows-terminal.json = %s", got["windows-terminal.json"])
	}
	var dropped []string
	for _, n := range report.Notes {
		if n.Kind == Dropped {
			dropped = append(dropped, n.File+":"+itoa(n.Line))
		}
	}
	if strings.Join(dropped, ",") != "bash/.bashrc:2" {
		t.Errorf("dropped = %v", dropped)
	}

	if _, err := Capture(o); err != nil {
		t.Fatal(err)
	}
	if again := readTree(t, out); !reflect.DeepEqual(again, got) {
		t.Error("a second capture must write the same bytes")
	}

	write(t, filepath.Join(home, ".gitconfig"), "[user]\n\tname = X\n")
	if _, err := Capture(o); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "git", ".gitconfig")); !os.IsNotExist(err) {
		t.Error("a file the capture no longer writes must not be left behind")
	}
}

func sorted(s []string) []string {
	out := append([]string(nil), s...)
	sort.Strings(out)
	return out
}

func TestCaptureWritesHomePartsOnlyToHomeOut(t *testing.T) {
	home := t.TempDir()
	write(t, filepath.Join(home, "Documents", "WindowsPowerShell", "Microsoft.PowerShell_profile.ps1"),
		"Set-Alias g git\n. "+filepath.Join(home, "x.ps1")+"\n")
	out := filepath.Join(t.TempDir(), "public")
	homeOut := filepath.Join(t.TempDir(), "private")
	o := Options{Home: home, Out: out, Filter: NewFilter(home, nil)}
	if _, err := Capture(o); err != nil { // an earlier capture left its home part in out
		t.Fatal(err)
	}

	o.HomeOut = homeOut
	report, err := Capture(o)
	if err != nil {
		t.Fatal(err)
	}
	rel := "powershell/WindowsPowerShell/Microsoft.PowerShell_profile.ps1"
	if got := readTree(t, out); !reflect.DeepEqual(got, map[string]string{rel: "Set-Alias g git\n"}) {
		t.Errorf("public folder = %v", got)
	}
	if got := readTree(t, homeOut); len(got) != 1 || !strings.Contains(got[rel+".home"], "x.ps1") {
		t.Errorf("private folder = %v", got)
	}
	if !reflect.DeepEqual(report.Files, []string{rel}) || !reflect.DeepEqual(report.HomeFiles, []string{rel + ".home"}) {
		t.Errorf("report files = %v, home files = %v", report.Files, report.HomeFiles)
	}
}

func TestCaptureTakesTheLeanGitBashFilesAndLeavesOutAgtkLoadLines(t *testing.T) {
	home := t.TempDir()
	agtk := "# added by agtk: loads the shared terminal setup\n[ -f ~/.agtk/terminal/bash/.bashrc ] && . ~/.agtk/terminal/bash/.bashrc\n"
	write(t, filepath.Join(home, ".bashrc"), "alias ll='ls -la'\n"+agtk)
	write(t, filepath.Join(home, ".config", "bash", "lean.bashrc"), "shopt -s histappend\n")
	write(t, filepath.Join(home, ".config", "git", "git-prompt.sh"), "PS1='$ '\n")
	write(t, filepath.Join(home, ".config", "starship", "bash.toml"), "add_newline = true\n")
	out := filepath.Join(t.TempDir(), "terminal")

	if _, err := Capture(Options{Home: home, Out: out, Filter: NewFilter(home, nil)}); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"bash/.bashrc":       "alias ll='ls -la'\n",
		"bash/lean.bashrc":   "shopt -s histappend\n",
		"bash/git-prompt.sh": "PS1='$ '\n",
		"starship/bash.toml": "add_newline = true\n",
	}
	if got := readTree(t, out); !reflect.DeepEqual(got, want) {
		t.Errorf("captured %v, want %v", got, want)
	}
}

func TestCaptureKeepsTheLinesAfterAnAgtkMarkerWhoseLoadLineIsGone(t *testing.T) {
	home := t.TempDir()
	write(t, filepath.Join(home, ".bashrc"), "# added by agtk: loads the shared terminal setup\nalias ll='ls -la'\nalias g=git\n")
	out := filepath.Join(t.TempDir(), "terminal")
	if _, err := Capture(Options{Home: home, Out: out, Filter: NewFilter(home, nil)}); err != nil {
		t.Fatal(err)
	}
	if got := readTree(t, out)["bash/.bashrc"]; !strings.Contains(got, "alias ll='ls -la'\nalias g=git\n") {
		t.Errorf("bash/.bashrc = %q, the user's lines must stay", got)
	}
}
