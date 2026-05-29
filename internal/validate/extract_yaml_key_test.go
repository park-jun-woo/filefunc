//ff:func feature=validate type=util control=iteration dimension=1
//ff:what test: TestExtractYAMLKey
package validate

import "testing"

func TestExtractYAMLKey(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"validate: description", "validate"},
		{"- validate", "validate"},
		{"  indented: value", "indented"},
		{"plain", "plain"},
		{"- nested: thing", "nested"},
	}
	for _, c := range cases {
		if got := extractYAMLKey(c.in); got != c.want {
			t.Errorf("extractYAMLKey(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
