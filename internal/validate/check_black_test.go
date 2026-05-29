//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckBlack
package validate

import (
	"os"
	"strings"
	"testing"
)

func TestCheckBlack(t *testing.T) {
	// black not on PATH → single N4 ERROR
	orig := os.Getenv("PATH")
	os.Setenv("PATH", "")
	missing := CheckBlack([]string{"testdata/py_unformatted.py"})
	os.Setenv("PATH", orig)
	if len(missing) != 1 || !strings.Contains(missing[0].Message, "black not installed") {
		t.Fatalf("not-installed: got %v", missing)
	}

	// black present but empty paths → nil
	if got := CheckBlack(nil); got != nil {
		t.Errorf("empty paths: expected nil, got %v", got)
	}

	// formatted file → no violations
	if got := CheckBlack([]string{"testdata/py_formatted.py"}); len(got) != 0 {
		t.Errorf("clean: expected none, got %v", got)
	}

	// unformatted file → N4 violation
	bad := CheckBlack([]string{"testdata/py_unformatted.py"})
	if len(bad) == 0 || bad[0].Rule != "N4" {
		t.Errorf("unformatted: expected N4, got %v", bad)
	}
}
