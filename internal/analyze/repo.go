// Package analyze collects what the work on a machine looks like: repos, the user's own
// commits, installed tools and the terminal. It only reads; the result stays on disk
// (analysis.json) until the user lets a model read it.
package analyze

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Repo is what one repository's files say about its stack.
type Repo struct {
	Name      string         `json:"name"`
	Path      string         `json:"path"`
	Languages map[string]int `json:"languages"` // language -> source file count
	Build     []string       `json:"build"`     // build and deploy tools, by marker file
	CI        []string       `json:"ci"`
	Tests     []string       `json:"tests"`             // test frameworks named in build files
	Commits   *Commits       `json:"commits,omitempty"` // nil when the repo has no user.email
}

// maxFiles bounds the walk of one repo; a monorepo's language mix is clear long before.
const maxFiles = 50000

var skipDirs = map[string]bool{
	".git": true, "node_modules": true, "target": true, "build": true, "dist": true, "out": true,
	"bin": true, "obj": true, "vendor": true, ".venv": true, "venv": true, "__pycache__": true,
	".idea": true, ".gradle": true, ".vs": true, ".vscode": true,
}

var languages = map[string]string{
	".java": "java", ".kt": "kotlin", ".kts": "kotlin", ".scala": "scala", ".groovy": "groovy",
	".go": "go", ".py": "python", ".ts": "typescript", ".tsx": "typescript", ".js": "javascript",
	".jsx": "javascript", ".mjs": "javascript", ".cs": "csharp", ".fs": "fsharp", ".rs": "rust",
	".c": "c", ".h": "c", ".cpp": "cpp", ".cc": "cpp", ".hpp": "cpp", ".rb": "ruby", ".php": "php",
	".swift": "swift", ".sql": "sql", ".sh": "shell", ".ps1": "powershell", ".tf": "terraform",
	".vue": "vue", ".svelte": "svelte", ".dart": "dart", ".r": "r", ".ipynb": "jupyter",
}

// buildFiles maps a file name to a build or deploy tool.
var buildFiles = map[string]string{
	"pom.xml": "maven", "build.gradle": "gradle", "build.gradle.kts": "gradle", "package.json": "npm",
	"pyproject.toml": "python", "requirements.txt": "python", "go.mod": "go", "Cargo.toml": "cargo",
	"Dockerfile": "docker", "docker-compose.yml": "docker", "docker-compose.yaml": "docker",
	"compose.yml": "docker", "compose.yaml": "docker", "Chart.yaml": "helm",
	"kustomization.yaml": "kubernetes", "build.sbt": "sbt",
}

var ciFiles = map[string]string{
	".gitlab-ci.yml": "gitlab_ci", "Jenkinsfile": "jenkins", "azure-pipelines.yml": "azure_pipelines",
	"bitbucket-pipelines.yml": "bitbucket_pipelines",
}

// testMarkers are looked for in the build files that name test dependencies.
var testMarkers = map[string][]string{
	"maven":  {"junit", "testng", "spock"},
	"gradle": {"junit", "testng", "spock"},
	"npm":    {"jest", "vitest", "mocha", "playwright", "cypress"},
	"python": {"pytest"},
}

// Inspect reads one repository's files. Unreadable parts are skipped, not reported.
func Inspect(dir string) Repo {
	r := Repo{Name: filepath.Base(dir), Path: dir, Languages: map[string]int{}}
	build, ci, tests := map[string]bool{}, map[string]bool{}, map[string]bool{}
	files := 0
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if p != dir && skipDirs[name] {
				return filepath.SkipDir
			}
			return nil
		}
		if files++; files > maxFiles {
			return filepath.SkipAll
		}
		if lang, ok := languages[strings.ToLower(filepath.Ext(name))]; ok {
			r.Languages[lang]++
		}
		switch {
		case strings.HasSuffix(name, "_test.go"):
			tests["go_test"] = true
		case strings.HasSuffix(name, ".csproj") || strings.HasSuffix(name, ".sln"):
			build["dotnet"] = true
		case strings.HasSuffix(name, ".tf"):
			build["terraform"] = true
		case name == "conftest.py":
			tests["pytest"] = true
		}
		if tool, ok := buildFiles[name]; ok {
			build[tool] = true
			if markers := testMarkers[tool]; markers != nil {
				if b, err := readSmall(p); err == nil {
					for _, m := range markers {
						if strings.Contains(strings.ToLower(b), m) {
							tests[m] = true
						}
					}
				}
			}
		}
		if c, ok := ciFiles[name]; ok {
			ci[c] = true
		}
		if filepath.Base(filepath.Dir(p)) == "workflows" && filepath.Base(filepath.Dir(filepath.Dir(p))) == ".github" {
			ci["github_actions"] = true
		}
		return nil
	})
	r.Build, r.CI, r.Tests = keys(build), keys(ci), keys(tests)
	return r
}

// readSmall reads a build file, skipping anything over 1 MB.
func readSmall(p string) (string, error) {
	if st, err := os.Stat(p); err != nil || st.Size() > 1<<20 {
		return "", fs.ErrInvalid
	}
	b, err := os.ReadFile(p)
	return string(b), err
}

func keys(m map[string]bool) []string {
	out := []string{}
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
