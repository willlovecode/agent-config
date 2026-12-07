package analyze

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// DefaultRoots are the existing folders code usually lives in on a work machine.
func DefaultRoots(home string) []string {
	seen := map[string]bool{}
	var out []string
	for _, d := range []string{"Code", "code", "source/repos", "IdeaProjects", "git", "projects", "dev", "workspace"} {
		p := filepath.Join(home, filepath.FromSlash(d))
		if st, err := os.Stat(p); err != nil || !st.IsDir() || seen[pathKey(p)] {
			continue
		}
		seen[pathKey(p)] = true
		out = append(out, p)
	}
	return out
}

// pathKey compares paths the way the file system does: Code and code are one folder on Windows.
func pathKey(p string) string {
	p = filepath.Clean(p)
	if runtime.GOOS == "windows" {
		return strings.ToLower(p)
	}
	return p
}

// FindRepos lists the git repositories under the roots, at most depth folders down.
// It does not look inside a repository for more, and skips missing roots.
func FindRepos(roots []string, depth int) []string {
	seen := map[string]bool{}
	var out []string
	var walk func(dir string, left int)
	walk = func(dir string, left int) {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			dir = filepath.Clean(dir)
			if key := pathKey(dir); !seen[key] {
				seen[key] = true
				out = append(out, dir)
			}
			return
		}
		if left == 0 {
			return
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range entries {
			if e.IsDir() && !skipDirs[e.Name()] {
				walk(filepath.Join(dir, e.Name()), left-1)
			}
		}
	}
	for _, r := range roots {
		walk(r, depth)
	}
	sort.Strings(out)
	return out
}
