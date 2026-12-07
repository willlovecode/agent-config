package analyze

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// TestMain lets the test binary stand in for copilot: with FAKE_COPILOT_DIR set it logs
// its arguments and stdin there and prints the next canned answer (answer1, answer2, ...).
func TestMain(m *testing.M) {
	if dir := os.Getenv("FAKE_COPILOT_DIR"); dir != "" {
		n := 1
		for ; ; n++ {
			if _, err := os.Stat(filepath.Join(dir, "call"+strconv.Itoa(n)+".args")); os.IsNotExist(err) {
				break
			}
		}
		stdin, _ := io.ReadAll(os.Stdin)
		os.WriteFile(filepath.Join(dir, fmt.Sprintf("call%d.args", n)), []byte(strings.Join(os.Args[1:], "\n")), 0o644)
		os.WriteFile(filepath.Join(dir, fmt.Sprintf("call%d.stdin", n)), stdin, 0o644)
		answer, err := os.ReadFile(filepath.Join(dir, fmt.Sprintf("answer%d", n)))
		if err != nil {
			fmt.Fprintln(os.Stderr, "no canned answer")
			os.Exit(1)
		}
		if code, ok := strings.CutPrefix(string(answer), "EXIT "); ok {
			c, msg, _ := strings.Cut(code, " ")
			fmt.Fprintln(os.Stderr, msg)
			n, _ := strconv.Atoi(c)
			os.Exit(n)
		}
		os.Stdout.Write(answer)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// fakeCopilot prepares canned answers and returns the options that run the fake.
func fakeCopilot(t *testing.T, answers ...string) (ReadOptions, string) {
	t.Helper()
	dir := t.TempDir()
	for i, a := range answers {
		os.WriteFile(filepath.Join(dir, fmt.Sprintf("answer%d", i+1)), []byte(a), 0o644)
	}
	t.Setenv("FAKE_COPILOT_DIR", dir)
	return ReadOptions{
		Command: os.Args[0],
		Model:   "claude-sonnet-5.5",
		Choices: map[string][]string{
			"work":       {"greenfield", "legacy_migration", "testing"},
			"stacks":     {"java", "python"},
			"frameworks": {"spring", "react"},
		},
	}, dir
}

func sampleAnalysis() *Analysis {
	return &Analysis{Repos: []Repo{{
		Name: "billing", Path: `C:\Users\someone\Code\billing`, Languages: map[string]int{"java": 120},
		Build: []string{"maven"}, Tests: []string{"junit"},
		Commits: &Commits{Count: 40, Keywords: map[string]int{"migrate": 12, "fix": 9}},
	}}, Terminal: Terminal{Shells: []string{"pwsh"}, WindowsTerminal: &WindowsTerminal{
		Settings: `C:\Users\someone\AppData\Local\Microsoft\Windows Terminal\settings.json`, DefaultProfile: "PowerShell",
	}}}
}

func TestReadAsksCopilotWithoutToolsAndKeepsKnownValues(t *testing.T) {
	o, dir := fakeCopilot(t, "Here you go:\n```json\n"+`{
  "work": ["legacy_migration", "testing", "astrology"],
  "stacks": ["java"],
  "frameworks": ["spring"],
  "evidence": {"legacy_migration": "billing: 12 of 40 commits migrate"},
  "terminal": {"default_shell": "pwsh", "notes": "Windows Terminal"},
  "packs": ["core", "java"],
  "rules": ["Pin current behaviour with tests before changing legacy code."]
}`+"\n```\n")
	o.Excerpts = []Excerpt{{Repo: "billing", File: "pom.xml", Text: "<artifactId>spring-boot</artifactId>"}}
	r, err := ReadWithCopilot(context.Background(), sampleAnalysis(), o)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"legacy_migration", "testing"}; !reflect.DeepEqual(r.Work, want) {
		t.Errorf("work = %v, want %v (unknown values dropped)", r.Work, want)
	}
	if !reflect.DeepEqual(r.Stacks, []string{"java"}) || !reflect.DeepEqual(r.Frameworks, []string{"spring"}) {
		t.Errorf("stacks %v frameworks %v", r.Stacks, r.Frameworks)
	}
	if r.Evidence["legacy_migration"] == "" || r.Terminal.DefaultShell != "pwsh" || len(r.Rules) != 1 || r.Model != "claude-sonnet-5.5" {
		t.Errorf("reading = %+v", r)
	}

	args, _ := os.ReadFile(filepath.Join(dir, "call1.args"))
	for _, want := range []string{"--model\nclaude-sonnet-5.5", "--silent", "--available-tools="} {
		if !strings.Contains(string(args), want) {
			t.Errorf("args lack %q:\n%s", want, args)
		}
	}
	stdin, _ := os.ReadFile(filepath.Join(dir, "call1.stdin"))
	for _, want := range []string{"billing", `"migrate": 12`, "legacy_migration", "spring-boot", "pom.xml"} {
		if !strings.Contains(string(stdin), want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
	if strings.Contains(string(stdin), `C:\\Users\\someone`) || strings.Contains(string(stdin), `C:\Users\someone`) {
		t.Error("the prompt must not carry local paths")
	}
}

const validAnswer = `{"work": ["testing"], "stacks": [], "frameworks": [], "evidence": {}, "terminal": {}, "packs": [], "rules": []}`

func TestReadRetriesABadAnswerOnce(t *testing.T) {
	o, dir := fakeCopilot(t, "I think it is mostly Java.", validAnswer)
	r, err := ReadWithCopilot(context.Background(), sampleAnalysis(), o)
	if err != nil || !reflect.DeepEqual(r.Work, []string{"testing"}) {
		t.Fatalf("second answer should be used: %+v %v", r, err)
	}
	if again, _ := os.ReadFile(filepath.Join(dir, "call2.stdin")); !strings.Contains(string(again), "not valid") {
		t.Errorf("the retry should say what was wrong:\n%.300s", again)
	}

	o, dir = fakeCopilot(t, "no json", "still no json", validAnswer)
	if _, err := ReadWithCopilot(context.Background(), sampleAnalysis(), o); err == nil {
		t.Error("two bad answers must give an error")
	}
	if _, err := os.Stat(filepath.Join(dir, "call3.args")); !os.IsNotExist(err) {
		t.Error("only one retry")
	}
}

func TestReadDoesNotFallBackWhenTheModelIsMissing(t *testing.T) {
	o, dir := fakeCopilot(t, "EXIT 1 Error: model claude-sonnet-5.5 is not available", validAnswer)
	_, err := ReadWithCopilot(context.Background(), sampleAnalysis(), o)
	if err == nil || !strings.Contains(err.Error(), "claude-sonnet-5.5 is not available") {
		t.Fatalf("error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "call2.args")); !os.IsNotExist(err) {
		t.Error("a missing model is not retried, with this or any other model")
	}
}
