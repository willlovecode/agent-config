package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/willlovecode/agent-config/internal/analyze"
	"github.com/willlovecode/agent-config/internal/scan"
	"github.com/willlovecode/agent-config/internal/wizard"
)

type rootList []string

func (r *rootList) String() string     { return strings.Join(*r, ",") }
func (r *rootList) Set(v string) error { *r = append(*r, v); return nil }

func runAnalyze(args []string) error {
	fs := flag.NewFlagSet("analyze", flag.ExitOnError)
	var roots rootList
	fs.Var(&roots, "root", "folder to look for repos in (repeatable; default: the usual code folders)")
	depth := fs.Int("depth", 3, "folders below a root to look for repos")
	days := fs.Int("days", 180, "count your own commits from this many days back")
	out := fs.String("out", "", "where to write the facts (default: analysis.json in agtk's config folder)")
	factsOnly := fs.Bool("facts-only", false, "collect the facts and send nothing to Copilot")
	yes := fs.Bool("yes", false, "send the facts to Copilot without asking")
	model := fs.String("model", analyze.DefaultModel, "the Copilot model that reads the facts")
	fs.Parse(args)
	if len(roots) == 0 {
		roots = analyze.DefaultRoots(home())
	}
	path := *out
	if path == "" {
		p, err := analyze.Path()
		if err != nil {
			return err
		}
		path = p
	}
	a := analyze.Collect(analyze.Options{Roots: roots, Depth: *depth, Days: *days})
	if err := a.Save(path); err != nil {
		return err
	}
	printAnalysis(os.Stdout, a)
	fmt.Printf("\nWrote %s. Nothing was sent anywhere yet.\n", path)
	if *factsOnly {
		return nil
	}
	return readFacts(a, path, *model, *yes)
}

// readFacts lets Copilot CLI read the facts, after showing what it would get.
func readFacts(a *analyze.Analysis, path, model string, yes bool) error {
	copilot := &scan.Program{Name: "copilot", Args: []string{"--version"}}
	scan.Look([]*scan.Program{copilot})
	if !copilot.Available() {
		fmt.Println("Copilot CLI is not installed, so nothing is sent; the wizard asks without pre-filled answers.")
		return nil
	}
	excerpts := analyze.SelectExcerpts(a, 8, 2000, 40000)
	fmt.Printf("\nNext: Copilot CLI (%s, no tools) reads the facts above without local paths, and the start of %d files:\n", model, len(excerpts))
	for _, e := range excerpts {
		fmt.Printf("  %s/%s\n", e.Repo, e.File)
	}
	if !yes {
		if st, err := os.Stdin.Stat(); err != nil || st.Mode()&os.ModeCharDevice == 0 {
			fmt.Println("Not asked in a terminal, so nothing is sent. Run again with --yes to send.")
			return nil
		}
		fmt.Print("Send this to Copilot? [y/N] ")
		var answer string
		fmt.Scanln(&answer)
		if !strings.EqualFold(strings.TrimSpace(answer), "y") {
			fmt.Println("Nothing sent.")
			return nil
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	r, err := analyze.ReadWithCopilot(ctx, a, analyze.ReadOptions{Model: model, Choices: wizard.AnalysisChoices(), Excerpts: excerpts})
	if err != nil {
		return fmt.Errorf("Copilot did not read the facts (they stay saved): %w", err)
	}
	a.Reading = r
	if err := a.Save(path); err != nil {
		return err
	}
	fmt.Printf("\nCopilot's reading (%s):\n  Work:       %s\n  Stacks:     %s\n  Frameworks: %s\n",
		r.Model, strings.Join(r.Work, ", "), strings.Join(r.Stacks, ", "), strings.Join(r.Frameworks, ", "))
	for _, rule := range r.Rules {
		fmt.Printf("  Suggested rule: %s\n", rule)
	}
	fmt.Println("The wizard pre-fills these answers for the next 30 days; you confirm or change them there.")
	return nil
}

func printAnalysis(w io.Writer, a *analyze.Analysis) {
	langs, build := map[string]int{}, map[string]int{}
	work := map[string]int{}
	commits := 0
	for _, r := range a.Repos {
		for l, n := range r.Languages {
			langs[l] += n
		}
		for _, b := range r.Build {
			build[b]++
		}
		if r.Commits != nil {
			commits += r.Commits.Count
			for k, n := range r.Commits.Keywords {
				work[k] += n
			}
		}
	}
	fmt.Fprintf(w, "Repos:     %d under %s\n", len(a.Repos), strings.Join(a.Roots, ", "))
	fmt.Fprintf(w, "Languages: %s (source files)\n", top(langs, 6))
	fmt.Fprintf(w, "Build:     %s (repos)\n", top(build, 8))
	fmt.Fprintf(w, "Your work: %d commits since %s; %s\n", commits, a.Since.Format("2006-01-02"), top(work, 8))
	var names []string
	for _, t := range a.Tools {
		names = append(names, strings.TrimSpace(t.Name+" "+t.Version))
	}
	fmt.Fprintf(w, "Tools:     %s\n", strings.Join(names, ", "))
	fmt.Fprintf(w, "Shells:    %s\n", strings.Join(a.Terminal.Shells, ", "))
	if wt := a.Terminal.WindowsTerminal; wt != nil {
		fmt.Fprintf(w, "Terminal:  Windows Terminal, default %q, font %q, scheme %q\n", wt.DefaultProfile, wt.Font, wt.ColorScheme)
	}
}

// top formats the n largest counts as "a 12, b 3".
func top(m map[string]int, n int) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if m[keys[i]] != m[keys[j]] {
			return m[keys[i]] > m[keys[j]]
		}
		return keys[i] < keys[j]
	})
	if len(keys) > n {
		keys = keys[:n]
	}
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = fmt.Sprintf("%s %d", k, m[k])
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, ", ")
}
