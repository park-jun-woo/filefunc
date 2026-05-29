//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseFFIgnore
package walk

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseFFIgnore(t *testing.T) {
	// non-existent file → nil
	if got := ParseFFIgnore(filepath.Join(t.TempDir(), "nope")); got != nil {
		t.Errorf("missing file: want nil, got %v", got)
	}

	// file with comments and blank lines → only real patterns
	dir := t.TempDir()
	path := filepath.Join(dir, ".ffignore")
	if err := os.WriteFile(path, []byte("# comment\n\nvendor/\n*.tmp\n"), 0644); err != nil {
		t.Fatal(err)
	}
	patterns := ParseFFIgnore(path)
	if len(patterns) != 2 || patterns[0] != "vendor/" || patterns[1] != "*.tmp" {
		t.Errorf("patterns = %v, want [vendor/ *.tmp]", patterns)
	}
}
