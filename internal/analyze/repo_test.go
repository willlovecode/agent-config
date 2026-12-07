package analyze

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// tree writes files (path -> content) under a new temp folder and returns it.
func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestInspectReadsLanguagesBuildCIAndTests(t *testing.T) {
	dir := tree(t, map[string]string{
		"pom.xml":                        "<project><artifactId>junit-jupiter</artifactId></project>",
		"src/main/java/a/Trade.java":     "class Trade {}",
		"src/main/java/a/Book.java":      "class Book {}",
		"src/test/java/a/TradeTest.java": "class TradeTest {}",
		"web/app.ts":                     "export {}",
		"web/package.json":               `{"devDependencies": {"vitest": "1"}}`,
		"Dockerfile":                     "FROM eclipse-temurin:17",
		".github/workflows/ci.yml":       "on: push",
		"node_modules/lib/index.js":      "skipped",
		"target/classes/Generated.java":  "skipped",
		"README.md":                      "# not code",
	})
	r := Inspect(dir)
	if want := map[string]int{"java": 3, "typescript": 1}; !reflect.DeepEqual(r.Languages, want) {
		t.Errorf("languages = %v, want %v", r.Languages, want)
	}
	if want := []string{"docker", "maven", "npm"}; !reflect.DeepEqual(r.Build, want) {
		t.Errorf("build = %v, want %v", r.Build, want)
	}
	if want := []string{"github_actions"}; !reflect.DeepEqual(r.CI, want) {
		t.Errorf("ci = %v, want %v", r.CI, want)
	}
	if want := []string{"junit", "vitest"}; !reflect.DeepEqual(r.Tests, want) {
		t.Errorf("tests = %v, want %v", r.Tests, want)
	}
	if r.Name != filepath.Base(dir) || r.Path != dir {
		t.Errorf("name %q path %q", r.Name, r.Path)
	}
}
