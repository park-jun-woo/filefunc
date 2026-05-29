//ff:func feature=validate type=util control=sequence
//ff:what test: TestBuildImportGraph
package validate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
	"github.com/park-jun-woo/filefunc/internal/parse"
)

func TestBuildImportGraph(t *testing.T) {
	root, err := filepath.Abs("testdata/py_circular")
	if err != nil {
		t.Fatal(err)
	}
	paths := []string{
		filepath.Join(root, "a.py"),
		filepath.Join(root, "b.py"),
		filepath.Join(root, "c.py"),
	}
	pyFiles, err := parse.ParsePythonFiles(paths)
	if err != nil {
		t.Fatal(err)
	}

	graph := buildImportGraph(pyFiles, root)

	// each file resolves to exactly one in-project edge (a→b→c→a)
	if len(graph) != 3 {
		t.Fatalf("expected 3 nodes, got %d: %v", len(graph), graph)
	}
	aPath := filepath.Join(root, "a.py")
	bPath := filepath.Join(root, "b.py")
	edges, ok := graph[aPath]
	if !ok {
		t.Fatalf("missing node for a.py: %v", graph)
	}
	if len(edges) != 1 || edges[0] != bPath {
		t.Errorf("a.py edges = %v, want [%s]", edges, bPath)
	}

	// filepath.Abs error path: cwd removed while a relative path is given
	// → os.Getwd fails → the file is skipped (continue).
	orig, _ := os.Getwd()
	tmp, err := os.MkdirTemp("", "tsma_cwd")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(orig)
	os.RemoveAll(tmp)

	skipped := buildImportGraph([]*model.PythonFile{{Path: "rel.py"}}, root)
	if len(skipped) != 0 {
		t.Errorf("expected file skipped on Abs error, got %v", skipped)
	}
}
