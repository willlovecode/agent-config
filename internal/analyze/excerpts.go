package analyze

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// excerptFiles are the only files a model sees, read from a repo's root, in this order.
var excerptFiles = []string{"readme.md", "readme", "readme.adoc", "readme.rst", "pom.xml", "build.gradle",
	"build.gradle.kts", "package.json", "pyproject.toml", "go.mod", "dockerfile"}

// secretLine matches lines that may hold credentials; they are dropped from excerpts.
var secretLine = regexp.MustCompile(`(?i)passw|secret|token|api[_-]?key|credential|private[_-]?key`)

// SelectExcerpts picks the start of known files from the repos with the most own
// commits: at most maxRepos repos, perFile bytes a file and total bytes overall.
func SelectExcerpts(a *Analysis, maxRepos, perFile, total int) []Excerpt {
	repos := make([]Repo, 0, len(a.Repos))
	for _, r := range a.Repos {
		if r.Commits != nil && r.Commits.Count > 0 {
			repos = append(repos, r)
		}
	}
	sort.SliceStable(repos, func(i, j int) bool { return repos[i].Commits.Count > repos[j].Commits.Count })
	if len(repos) > maxRepos {
		repos = repos[:maxRepos]
	}
	var out []Excerpt
	used := 0
	for _, r := range repos {
		entries, err := os.ReadDir(r.Path)
		if err != nil {
			continue
		}
		names := map[string]string{} // lower-case name -> real name
		for _, e := range entries {
			if !e.IsDir() {
				names[strings.ToLower(e.Name())] = e.Name()
			}
		}
		for _, want := range excerptFiles {
			name, ok := names[want]
			if !ok {
				continue
			}
			text, err := readSmall(filepath.Join(r.Path, name))
			if err != nil {
				continue
			}
			text = clip(dropSecrets(text), perFile)
			if used+len(text) > total {
				return out
			}
			used += len(text)
			out = append(out, Excerpt{Repo: r.Name, File: name, Text: text})
		}
	}
	return out
}

func dropSecrets(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	kept := lines[:0]
	for _, l := range lines {
		if !secretLine.MatchString(l) {
			kept = append(kept, l)
		}
	}
	return strings.Join(kept, "\n")
}

// clip cuts text to at most n bytes, at the last line break when there is one.
func clip(text string, n int) string {
	if len(text) <= n {
		return text
	}
	text = text[:n]
	if i := strings.LastIndex(text, "\n"); i > 0 {
		text = text[:i]
	}
	return strings.ToValidUTF8(text, "")
}
