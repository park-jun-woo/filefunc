//ff:func feature=validate type=util control=iteration dimension=1
//ff:what test: TestParsePrettierLine
package validate

import "testing"

func TestParsePrettierLine(t *testing.T) {
	// a warn line with a file path → returns the path
	if got := parsePrettierLine("[warn] src/index.ts"); got != "src/index.ts" {
		t.Errorf("file line: got %q, want %q", got, "src/index.ts")
	}

	// non-warn line → empty
	if got := parsePrettierLine("All matched files use Prettier code style!"); got != "" {
		t.Errorf("non-warn line: got %q, want empty", got)
	}

	// warn line with no path → empty
	if got := parsePrettierLine("[warn]"); got != "" {
		t.Errorf("empty warn: got %q, want empty", got)
	}

	// summary warn lines → empty
	summaries := []string{
		"[warn] Code style issues found in 1 file.",
		"[warn] above file",
		"[warn] Run Prettier to fix",
	}
	for _, line := range summaries {
		if got := parsePrettierLine(line); got != "" {
			t.Errorf("summary %q: got %q, want empty", line, got)
		}
	}
}
