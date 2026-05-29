//ff:func feature=parse type=util control=sequence
//ff:what test: TestMatchFFIgnore
package walk

import "testing"

func TestMatchFFIgnore(t *testing.T) {
	patterns := []string{"vendor/", "*.log"}

	// matches a dir pattern
	if !MatchFFIgnore("vendor", "vendor", true, patterns) {
		t.Error("expected vendor/ to match vendor dir")
	}
	// matches a glob pattern
	if !MatchFFIgnore("a/b.log", "b.log", false, patterns) {
		t.Error("expected *.log to match b.log")
	}
	// no pattern matches
	if MatchFFIgnore("a/main.go", "main.go", false, patterns) {
		t.Error("expected main.go not to match any pattern")
	}
}
