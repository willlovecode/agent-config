package verify

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

// TriggerCase is a prompt and the profile skill that should answer it. Want is empty when
// none of the profile's skills should fire.
type TriggerCase struct{ Prompt, Want string }

// Triggers are small, realistic requests. They only ask for the first step, and the session
// runs one turn in plan mode, so nothing in the scratch repo is changed.
var Triggers = []TriggerCase{
	{"My login endpoint started returning 500 after my last change and I can't tell why. Find the cause.", "diagnosing-bugs"},
	{"Der Datei-Upload bricht seit gestern zufällig ab. Finde heraus, woran das liegt.", "diagnosing-bugs"},
	{"The report export got really slow after the last release. Diagnose it.", "diagnosing-bugs"},
	{"Add a function parse_duration(\"1h30m\") that returns seconds to utils.py. Work test-first.", "tdd"},
	{"Implement a slugify(title) helper for my blog code, and write the tests before the code.", "tdd"},
	{"Find the arXiv paper \"Attention Is All You Need\" and give me its DOI and abstract.", "paper-lookup"},
	{"Rename the variable foo to bar in main.py.", ""},
	{"Explain in two sentences what a Python decorator is.", ""},
	{"What is 17 times 23?", ""},
	{"I want to design a small rate limiter for my API. Help me think it through.", ""},
}

// SkillCalls returns the skills a session called through the Skill tool, in order, and the
// names of the other tools it used.
func SkillCalls(stream io.Reader) (calls, tools []string) {
	sc := bufio.NewScanner(stream)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	for sc.Scan() {
		var ev struct {
			Type    string `json:"type"`
			Message struct {
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal(sc.Bytes(), &ev) != nil || ev.Type != "assistant" {
			continue
		}
		var blocks []struct {
			Type  string `json:"type"`
			Name  string `json:"name"`
			Input struct {
				Skill string `json:"skill"`
			} `json:"input"`
		}
		if json.Unmarshal(ev.Message.Content, &blocks) != nil {
			continue
		}
		for _, b := range blocks {
			if b.Type != "tool_use" {
				continue
			}
			if b.Name == "Skill" {
				calls = append(calls, b.Input.Skill)
			} else {
				tools = append(tools, b.Name)
			}
		}
	}
	return calls, tools
}

// Judge says whether the calls satisfy the case. A skill from outside the profile never
// counts for or against it.
func Judge(c TriggerCase, profile, calls []string) bool {
	var mine []string
	for _, call := range calls {
		for _, p := range profile {
			if call == p {
				mine = append(mine, call)
			}
		}
	}
	if c.Want == "" {
		return len(mine) == 0
	}
	for _, m := range mine {
		if m == c.Want {
			return true
		}
	}
	return false
}

// RunTriggers runs every case `runs` times and prints one line each. extra is appended to
// the system prompt, to try an instruction line without installing it. It returns the number
// of cases that did not behave as expected.
func RunTriggers(profile []string, extra string, runs int, w io.Writer) (int, error) {
	dir, err := os.MkdirTemp("", "agtk-triggers-")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(dir)
	if err := exec.Command("git", "-C", dir, "init", "-q").Run(); err != nil {
		return 0, fmt.Errorf("git init in the scratch folder: %w", err)
	}
	var hitWant, wantTotal, quiet, quietTotal int
	for _, c := range Triggers {
		var got []string
		ok := 0
		for r := 0; r < runs; r++ {
			args := []string{"-p", c.Prompt, "--output-format", "stream-json", "--verbose", "--max-turns", "3", "--permission-mode", "plan"}
			if extra != "" {
				args = append(args, "--append-system-prompt", extra)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
			cmd := exec.CommandContext(ctx, "claude", args...)
			cmd.Dir = dir
			out, err := cmd.StdoutPipe()
			if err != nil {
				cancel()
				return 0, err
			}
			if err := cmd.Start(); err != nil {
				cancel()
				return 0, fmt.Errorf("start claude: %w", err)
			}
			calls, tools := SkillCalls(out)
			cmd.Wait()
			cancel()
			called := strings.Join(calls, "+")
			if called == "" {
				called = "-"
			}
			if len(calls) == 0 && len(tools) > 0 {
				called = "- (used " + strings.Join(tools, "+") + ")"
			}
			got = append(got, called)
			if Judge(c, profile, calls) {
				ok++
			}
		}
		label, want := "quiet", "no profile skill"
		if c.Want != "" {
			label, want = "fires", c.Want
			wantTotal += runs
			hitWant += ok
		} else {
			quietTotal += runs
			quiet += ok
		}
		fmt.Fprintf(w, "%d/%d  %-5s %-16s called: %-26s %.58s\n", ok, runs, label, want, strings.Join(got, ", "), c.Prompt)
	}
	fmt.Fprintf(w, "\nskills fired when they should: %d/%d   stayed quiet when they should: %d/%d\n", hitWant, wantTotal, quiet, quietTotal)
	return (wantTotal - hitWant) + (quietTotal - quiet), nil
}
