package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"

	agentconfig "github.com/willlovecode/agent-config"
	"github.com/willlovecode/agent-config/internal/analyze"
	"github.com/willlovecode/agent-config/internal/install"
	"github.com/willlovecode/agent-config/internal/terminal"
)

func runTerminal(args []string) error {
	if len(args) == 0 || args[0] != "capture" {
		return fmt.Errorf("usage: agtk terminal capture [--out DIR] [--home-out DIR] [--projects FILE] [--marker REGEXP]...")
	}
	h := home()
	fs := flag.NewFlagSet("terminal capture", flag.ExitOnError)
	out := fs.String("out", "terminal", "folder to write the captured setup to")
	projects := fs.String("projects", filepath.Join(h, "Code", "workspace", "projects.md"),
		"projects.md whose project names count as personal (skipped when missing)")
	workspace := filepath.Join(h, "Code", "workspace")
	homeOutDefault := ""
	if _, err := os.Stat(workspace); err == nil {
		homeOutDefault = filepath.Join(workspace, "terminal-home")
	}
	homeOut := fs.String("home-out", homeOutDefault,
		"private folder for the home parts, for private devices only (\"\": next to the common part)")
	var markers rootList
	fs.Var(&markers, "marker", "regexp for more personal text, moved to the home part (repeatable)")
	fs.Parse(args[1:])

	rulesFile := filepath.Join(*out, "home-only.txt")
	if b, err := os.ReadFile(rulesFile); err == nil {
		for _, rule := range terminal.ReadRules(string(b)) {
			if _, err := regexp.Compile(rule); err != nil {
				return fmt.Errorf("%s: %w", rulesFile, err)
			}
			markers = append(markers, rule)
		}
	}
	f := terminal.NewFilter(h, markers, gitIdentity()...)
	if b, err := os.ReadFile(filepath.Join(h, ".ssh", "config")); err == nil {
		f.AddNames("ssh host", terminal.SSHHosts(string(b)))
	}
	if b, err := os.ReadFile(*projects); err == nil {
		f.AddNames("project name", terminal.ProjectNames(string(b)))
	} else {
		fmt.Printf("No %s; project names are not filtered.\n", *projects)
	}
	wt := ""
	for _, p := range analyze.WindowsTerminalSettings(os.Getenv("LOCALAPPDATA")) {
		if _, err := os.Stat(p); err == nil {
			wt = p
			break
		}
	}
	r, err := terminal.Capture(terminal.Options{Home: h, WTSettings: wt, Out: *out, HomeOut: *homeOut, Filter: f})
	if err != nil {
		return err
	}
	fmt.Printf("Common part (every machine), %d files in %s:\n", len(r.Files), *out)
	for _, name := range r.Files {
		fmt.Println("  " + name)
	}
	if len(r.HomeFiles) > 0 {
		fmt.Printf("\nHome part (private devices only), %d files in %s:\n", len(r.HomeFiles), *homeOut)
		for _, name := range r.HomeFiles {
			fmt.Println("  " + name)
		}
	}
	if len(r.Notes) > 0 {
		fmt.Println("\nNot in the common part:")
	}
	for _, n := range r.Notes {
		where := n.File
		if n.Line > 0 {
			where += fmt.Sprintf(":%d", n.Line)
		}
		why := ""
		if n.Why != "" {
			why = " (" + n.Why + ")"
		}
		fmt.Printf("  %-60s %s%s\n", where, n.Kind, why)
	}
	fmt.Printf("\nRead the files before committing them. Never copy the home part to a work machine.\n")
	return nil
}

// gitIdentity is the global git user name and e-mail, which count as personal.
func gitIdentity() []string {
	var ids []string
	for _, key := range []string{"user.name", "user.email"} {
		if b, err := exec.Command("git", "config", "--global", key).Output(); err == nil {
			if v := strings.TrimSpace(string(b)); v != "" {
				ids = append(ids, v)
			}
		}
	}
	return ids
}

// withTerminal adds what the terminal step needs: the embedded common part, the home
// part from the private workspace repo, and where Windows keeps the settings.
func withTerminal(o install.Options) install.Options {
	if sub, err := fs.Sub(agentconfig.Assets, "terminal"); err == nil {
		o.Terminal = sub
	}
	o.TerminalHome = filepath.Join(o.Home, "Code", "workspace", "terminal-home")
	o.LocalAppData = os.Getenv("LOCALAPPDATA")
	o.ProgramFiles = os.Getenv("ProgramFiles")
	o.Documents = documentsUnder(o.Home, windowsDocuments())
	return o
}

// windowsDocuments is where Windows says Documents is. Company machines often move it to
// OneDrive, and PowerShell reads its profile from there.
var windowsDocuments = sync.OnceValue(func() string {
	if runtime.GOOS == "windows" {
		out, err := exec.Command("powershell.exe", "-NoProfile", "-Command", "[Environment]::GetFolderPath('MyDocuments')").Output()
		if d := strings.TrimSpace(string(out)); err == nil {
			return d
		}
	}
	return ""
})

// documentsUnder keeps found only when it lies under home. Windows reports the real
// user's folder even when home is a scratch folder, and a run there must not touch it.
func documentsUnder(home, found string) string {
	if rel, err := filepath.Rel(home, found); found != "" && err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
		return found
	}
	return filepath.Join(home, "Documents")
}
