package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/willlovecode/agent-config/internal/analyze"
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
	fmt.Printf("\nWrote %s. Nothing was sent anywhere; read it before letting a model see it.\n", path)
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
