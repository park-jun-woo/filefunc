//ff:func feature=parse type=util control=sequence
//ff:what test: TestFirstOrEmpty
package parse

import "testing"

func TestFirstOrEmpty(t *testing.T) {
	if got := firstOrEmpty(nil); got != "" {
		t.Errorf("firstOrEmpty(nil) = %q, want \"\"", got)
	}
	if got := firstOrEmpty([]string{}); got != "" {
		t.Errorf("firstOrEmpty([]) = %q, want \"\"", got)
	}
	if got := firstOrEmpty([]string{"a", "b"}); got != "a" {
		t.Errorf("firstOrEmpty([a b]) = %q, want a", got)
	}
}
