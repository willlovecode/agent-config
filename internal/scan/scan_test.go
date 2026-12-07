package scan

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// fakeProgram puts a command named name on PATH that prints out.
func fakeProgram(t *testing.T, name, out string) {
	t.Helper()
	dir := t.TempDir()
	file, body := filepath.Join(dir, name), "#!/bin/sh\necho '"+out+"'\n"
	if runtime.GOOS == "windows" {
		file, body = file+".bat", "@echo "+out+"\r\n"
	}
	if err := os.WriteFile(file, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
}

func TestLookTreatsAnInstallShimAsMissing(t *testing.T) {
	fakeProgram(t, "copilot", "GitHub Copilot CLI was not found. Run copilot in a terminal to install it")
	p := &Program{Name: "copilot", Args: []string{"--version"}}
	Look([]*Program{p})
	if p.Available() {
		t.Errorf("a shim that says the tool is missing must not count as installed: %+v", p)
	}
}

func TestLookReadsTheVersion(t *testing.T) {
	fakeProgram(t, "tool", "tool 1.2.3")
	p := &Program{Name: "tool", Args: []string{"--version"}}
	Look([]*Program{p})
	if !p.Available() || p.Version != "1.2.3" {
		t.Errorf("program = %+v", p)
	}
}
