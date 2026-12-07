package profile

import (
	"os"
	"path/filepath"
	"testing"
)

func writeProfile(t *testing.T, yaml string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "profile.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestContextBudgetOverridesTheDefaultInstructionLimit(t *testing.T) {
	p, err := Load(writeProfile(t, "description: work\nanswers:\n  use: company\ncontext_budget:\n  instructions: 5000\nitems: []\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := p.Limits(); got.Instructions != 5000 || got.SkillCount != 15 || got.SkillTokens != 1500 || got.AgentTokens != 400 {
		t.Errorf("limits = %+v", got)
	}
}

func TestProfileWithoutContextBudgetKeepsTheDefaults(t *testing.T) {
	p, err := Load(writeProfile(t, "description: home\nanswers:\n  use: personal\nitems: []\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := p.Limits(); got.Instructions != 1500 || got.SkillCount != 15 || got.SkillTokens != 1500 || got.AgentTokens != 400 {
		t.Errorf("limits = %+v", got)
	}
}

func TestContextBudgetRejectsUnknownKeys(t *testing.T) {
	if _, err := Load(writeProfile(t, "description: x\nanswers:\n  use: personal\ncontext_budget:\n  instruction: 5000\nitems: []\n")); err == nil {
		t.Error("a misspelled budget key must not load")
	}
}
