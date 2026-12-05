//ff:func feature=parse type=util control=sequence
//ff:what test: TestMatchFFIgnore
package walk

import "testing"

func TestMatchFFIgnore(t *testing.T) {
	rules := compileFFIgnore([]string{"vendor/", "*.log"})
	if !matchFFIgnore("vendor", true, rules) {
		t.Error("expected vendor/ to match vendor dir")
	}
	if !matchFFIgnore("a/b.log", false, rules) {
		t.Error("expected *.log to match a/b.log")
	}
	if matchFFIgnore("a/main.go", false, rules) {
		t.Error("expected main.go not to match any pattern")
	}
}
