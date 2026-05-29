//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckESLint
package validate

import (
	"os"
	"strings"
	"testing"
)

func TestCheckESLint(t *testing.T) {
	// eslint not on PATH → single N4 ERROR
	orig := os.Getenv("PATH")
	os.Setenv("PATH", "")
	missing := CheckESLint([]string{"testdata/ts_eslint_violation.ts"})
	os.Setenv("PATH", orig)
	if len(missing) != 1 || !strings.Contains(missing[0].Message, "eslint not installed") {
		t.Fatalf("not-installed: got %v", missing)
	}

	// empty paths → nil
	if got := CheckESLint(nil); got != nil {
		t.Errorf("empty paths: expected nil, got %v", got)
	}

	// eslint present but no discoverable config → non-JSON output → unmarshal fails → nil
	if got := CheckESLint([]string{"testdata/ts_eslint_violation.ts"}); got != nil {
		t.Errorf("no-config run: expected nil, got %v", got)
	}

	// eslint present with a discoverable config → JSON output with a lint error → N4 violation
	// testdata/eslint_cfg/ has a scoped (root:true) .eslintrc.json so it does not affect sibling tests.
	violations := CheckESLint([]string{"testdata/eslint_cfg/bad.js"})
	if len(violations) == 0 || violations[0].Rule != "N4" {
		t.Errorf("config run: expected N4 violation, got %v", violations)
	}
}
