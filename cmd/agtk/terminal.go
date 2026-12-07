package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/willlovecode/agent-config/internal/analyze"
	"github.com/willlovecode/agent-config/internal/terminal"
)

func runTerminal(args []string) error {
	if len(args) == 0 || args[0] != "capture" {
		return fmt.Errorf("usage: agtk terminal capture [--out DIR] [--marker REGEXP]...")
	}
	fs := flag.NewFlagSet("terminal capture", flag.ExitOnError)
	out := fs.String("out", "terminal", "folder to write the captured setup to")
	var markers rootList
	fs.Var(&markers, "marker", "regexp for more personal text, moved to the home part (repeatable)")
	fs.Parse(args[1:])

	h := home()
	f := terminal.NewFilter(h, markers, gitIdentity()...)
	wt := ""
	for _, p := range analyze.WindowsTerminalSettings(os.Getenv("LOCALAPPDATA")) {
		if _, err := os.Stat(p); err == nil {
			wt = p
			break
		}
	}
	r, err := terminal.Capture(terminal.Options{Home: h, WTSettings: wt, Out: *out, Filter: f})
	if err != nil {
		return err
	}
	fmt.Printf("Wrote %d files to %s:\n", len(r.Files), *out)
	for _, name := range r.Files {
		fmt.Println("  " + name)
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
	fmt.Printf("\nRead the files before committing them; *.home files stay on this machine.\n")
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
