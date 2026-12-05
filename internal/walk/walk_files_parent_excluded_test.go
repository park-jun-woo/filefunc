//ff:func feature=parse type=walker control=iteration dimension=1
//ff:what test: TestWalkFiles_ParentExcluded (제외된 디렉토리 안의 파일은 ! 로 되살릴 수 없고, dir/* 로 제외하면 되살릴 수 있다)
package walk

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func TestWalkFiles_ParentExcluded(t *testing.T) {
	dir := t.TempDir()
	for _, rel := range []string{"foo/x.go", "foo/y.go", "main.go"} {
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("package p"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	rels := func(patterns []string) []string {
		files, err := WalkFiles(dir, ".go", patterns)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, f := range files {
			r, _ := filepath.Rel(dir, f)
			out = append(out, filepath.ToSlash(r))
		}
		sort.Strings(out)
		return out
	}
	if got := rels([]string{"foo/", "!foo/x.go"}); len(got) != 1 || got[0] != "main.go" {
		t.Errorf("parent excluded: got %v, want [main.go]", got)
	}
	if got := rels([]string{"foo/*", "!foo/x.go"}); len(got) != 2 || got[0] != "foo/x.go" {
		t.Errorf("foo/* then !foo/x.go: got %v, want [foo/x.go main.go]", got)
	}
}
