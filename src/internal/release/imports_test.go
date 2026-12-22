package release_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// charmV1Prefix is the import path of the Charm v1 TUI stack. vigil is on charm.land v2
// (charm.land/bubbletea/v2, charm.land/bubbles/v2, charm.land/lipgloss/v2); v1 and v2 differ in
// the Model, View and key-message API, so a v1 import left behind compiles only against a v1
// module that nothing else in the module's graph keeps up to date. charm.land v2 itself requires
// a few github.com/charmbracelet/x/* libraries, which stay indirect in go.mod. If vigil ever needs
// one of them directly, name it here with the reason rather than loosening the prefix.
const charmV1Prefix = "github.com/charmbracelet/"

// goSourceFloor is the fewest .go files the walk must read under src/. The module held 70 on
// 2026-12-22 (find src -name '*.go' | wc -l); a walk rooted in the wrong place reads none.
const goSourceFloor = 60

// charmV1Imports returns the import paths in one Go source file that start with charmV1Prefix.
// It parses the import block rather than searching the text, so a comment or a string that
// mentions the path does not count and an aliased import does.
func charmV1Imports(t *testing.T, name string, src any) []string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), name, src, parser.ImportsOnly)
	if err != nil {
		t.Fatalf("parse %s: %v", name, err)
	}
	var bad []string
	for _, imp := range f.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			t.Fatalf("%s: unquote import %s: %v", name, imp.Path.Value, err)
		}
		if strings.HasPrefix(path, charmV1Prefix) {
			bad = append(bad, path)
		}
	}
	return bad
}

// No Go file under src/ imports github.com/charmbracelet/.
func TestNoCharmbraceletImports(t *testing.T) {
	srcDir := filepath.Join(repoRoot(t), "src")
	visited := 0
	err := filepath.WalkDir(srcDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != srcDir && skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") {
			return nil
		}
		visited++
		rel, _ := filepath.Rel(srcDir, path)
		for _, imp := range charmV1Imports(t, path, nil) {
			t.Errorf("src/%s imports %s; use the charm.land v2 module (charm.land/bubbletea/v2, charm.land/bubbles/v2, charm.land/lipgloss/v2)", rel, imp)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if visited < goSourceFloor {
		t.Fatalf("read %d Go files under src/, want at least %d: the walk is not looking where it should", visited, goSourceFloor)
	}
	t.Logf("read %d Go files under src/ (floor %d)", visited, goSourceFloor)
}

// The check above has to be able to fail, and to pass.
func TestCharmV1ImportCheckCanFail(t *testing.T) {
	positives := map[string]string{
		"plain":   "package p\nimport \"github.com/charmbracelet/lipgloss\"\n",
		"aliased": "package p\nimport tea \"github.com/charmbracelet/bubbletea\"\n",
		"grouped": "package p\nimport (\n\t\"fmt\"\n\t\"github.com/charmbracelet/bubbles/textinput\"\n)\n",
		"x":       "package p\nimport _ \"github.com/charmbracelet/x/ansi\"\n",
	}
	for name, src := range positives {
		if len(charmV1Imports(t, name+".go", src)) != 1 {
			t.Errorf("%s: a v1 import was not reported", name)
		}
	}
	negatives := map[string]string{
		"v2":      "package p\nimport (\n\ttea \"charm.land/bubbletea/v2\"\n\t\"charm.land/lipgloss/v2\"\n)\n",
		"comment": "package p\n// github.com/charmbracelet/lipgloss was replaced.\nimport \"fmt\"\n",
		"literal": "package p\nimport \"fmt\"\nvar s = \"github.com/charmbracelet/lipgloss\"\n",
		"none":    "package p\n",
	}
	for name, src := range negatives {
		if got := charmV1Imports(t, name+".go", src); len(got) != 0 {
			t.Errorf("%s: reported %v, but it imports no v1 package", name, got)
		}
	}
}
