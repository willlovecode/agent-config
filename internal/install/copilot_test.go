package install

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/willlovecode/agent-config/internal/routing"
)

func TestCopilotOnlyWritesCopilotFiles(t *testing.T) {
	o, _ := setup(t, "A", "copilot")
	if err := Apply(o); err != nil {
		t.Fatal(err)
	}
	cp := filepath.Join(o.Home, ".copilot")
	text := read(t, filepath.Join(cp, "instructions", "agtk.instructions.md"))
	if !strings.HasPrefix(text, "---\napplyTo: \"**\"\n---\n") {
		t.Errorf("instructions need applyTo frontmatter for every file:\n%.200s", text)
	}
	if !strings.Contains(text, "git push") {
		t.Error("without a Copilot hook the git guard must be a rule in the instructions")
	}
	for _, name := range []string{"scout", "implement", "review", "mechanic"} {
		if _, err := os.Stat(filepath.Join(cp, "agents", name+".agent.md")); err != nil {
			t.Errorf("agent %s: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(cp, "skills", "tdd", "SKILL.md")); err != nil {
		t.Errorf("skill tdd: %v", err)
	}
	for _, p := range []string{".claude", ".codex", ".gemini", ".agents"} {
		if _, err := os.Stat(filepath.Join(o.Home, p)); !os.IsNotExist(err) {
			t.Errorf("~/%s must not be written for a copilot-only profile (%v)", p, err)
		}
	}
}

// frontLines returns the lines between the leading --- fences.
func frontLines(t *testing.T, text string) []string {
	t.Helper()
	parts := strings.SplitN(text, "---\n", 3)
	if len(parts) != 3 || parts[0] != "" {
		t.Fatalf("no frontmatter:\n%s", text)
	}
	return strings.Split(strings.TrimSpace(parts[1]), "\n")
}

func TestCopilotAgentsGetCopilotToolsAndRoutedModels(t *testing.T) {
	o, _ := setup(t, "A", "copilot")
	o.Profile.Answers.Routing = "balanced"
	o.Profile.Answers.Plans = []string{"copilot_pro"}
	o.Profile.Answers.Models = []routing.Model{
		{Plan: "copilot_pro", Tool: routing.ToolCopilot, ID: routing.Haiku, Class: "fast"},
		{Plan: "copilot_pro", Tool: routing.ToolCopilot, ID: routing.Sonnet, Class: "standard"},
		{Plan: "copilot_pro", Tool: routing.ToolCopilot, ID: routing.Opus, Class: "deep"},
	}
	if err := Apply(o); err != nil {
		t.Fatal(err)
	}
	agents := filepath.Join(o.Home, ".copilot", "agents")
	for name, want := range map[string][]string{
		"scout":     {"name: scout", "tools: [read, search]", "model: " + routing.Haiku},
		"review":    {"name: review", "tools: [read, search, execute]", "model: " + routing.Opus},
		"implement": {"name: implement", "model: " + routing.Sonnet}, // no tools line: all tools
	} {
		text := read(t, filepath.Join(agents, name+".agent.md"))
		got := frontLines(t, text)
		var kept []string
		for _, l := range got {
			if !strings.HasPrefix(l, "description: ") {
				kept = append(kept, l)
			}
		}
		if strings.Join(kept, "\n") != strings.Join(want, "\n") {
			t.Errorf("%s frontmatter without description =\n%s\nwant\n%s", name, strings.Join(kept, "\n"), strings.Join(want, "\n"))
		}
		if len(kept) == len(got) {
			t.Errorf("%s lost its description", name)
		}
		if body := strings.SplitN(text, "---\n", 3)[2]; strings.TrimSpace(body) == "" {
			t.Errorf("%s lost its instructions", name)
		}
	}
}

func TestCopilotRerunChangesNothingAndUndoRemovesIt(t *testing.T) {
	o, _ := setup(t, "A", "copilot")
	if err := Apply(o); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	o.Out = &out
	if err := Apply(o); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Nothing changed; no backup kept.") {
		t.Errorf("a second apply must change nothing:\n%s", out.String())
	}
	files := func() (out []string) {
		filepath.WalkDir(filepath.Join(o.Home, ".copilot"), func(p string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				out = append(out, p)
			}
			return nil
		})
		return out
	}
	if n := len(files()); n < 6 { // instructions, 4 agents, skill files
		t.Fatalf("apply wrote only %d Copilot files", n)
	}
	if err := Undo(StateDir(o.Home), io.Discard); err != nil {
		t.Fatal(err)
	}
	if left := files(); len(left) > 0 {
		t.Errorf("undo left Copilot files: %v", left)
	}
}
