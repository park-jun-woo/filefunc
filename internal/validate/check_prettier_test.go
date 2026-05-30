//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckPrettier
package validate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckPrettier(t *testing.T) {
	// prettier not on PATH → single N4 ERROR
	orig := os.Getenv("PATH")
	os.Setenv("PATH", "")
	missing := CheckPrettier([]string{"testdata/ts_unformatted.ts"})
	os.Setenv("PATH", orig)
	if len(missing) != 1 || !strings.Contains(missing[0].Message, "prettier not installed") {
		t.Fatalf("not-installed: got %v", missing)
	}

	// stub prettier on PATH that reports a [warn] file on stdout and exits 1 → N4 violation
	dir := t.TempDir()
	stub := "#!/bin/sh\necho \"Checking formatting...\"\necho \"[warn] foo.ts\"\nexit 1\n"
	if err := os.WriteFile(filepath.Join(dir, "prettier"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	os.Setenv("PATH", dir)
	got := CheckPrettier([]string{"foo.ts"})
	empty := CheckPrettier(nil)
	os.Setenv("PATH", orig)

	if len(got) != 1 || got[0].Rule != "N4" || got[0].File != "foo.ts" {
		t.Errorf("stub run: expected N4 for foo.ts, got %v", got)
	}
	if empty != nil {
		t.Errorf("empty paths: expected nil, got %v", empty)
	}

	// stub prettier that exits 0 (well-formatted) → no violation
	clean := "#!/bin/sh\necho \"All matched files use Prettier code style!\"\nexit 0\n"
	if err := os.WriteFile(filepath.Join(dir, "prettier"), []byte(clean), 0o755); err != nil {
		t.Fatal(err)
	}
	os.Setenv("PATH", dir)
	ok := CheckPrettier([]string{"foo.ts"})
	os.Setenv("PATH", orig)
	if ok != nil {
		t.Errorf("clean run: expected nil, got %v", ok)
	}

	// stub prettier reporting multiple [warn] files plus a non-file noise line:
	// only the file lines become violations.
	multi := "#!/bin/sh\necho \"Checking formatting...\"\necho \"[warn] a.ts\"\necho \"[warn] b.ts\"\necho \"[warn] Code style issues found in the above file.\"\nexit 1\n"
	if err := os.WriteFile(filepath.Join(dir, "prettier"), []byte(multi), 0o755); err != nil {
		t.Fatal(err)
	}
	os.Setenv("PATH", dir)
	many := CheckPrettier([]string{"a.ts", "b.ts"})
	os.Setenv("PATH", orig)
	if len(many) != 2 || many[0].File != "a.ts" || many[1].File != "b.ts" {
		t.Errorf("multi run: expected violations for a.ts and b.ts, got %v", many)
	}
}
