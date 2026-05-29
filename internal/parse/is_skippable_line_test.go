//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestIsSkippableLine
package parse

import "testing"

func TestIsSkippableLine(t *testing.T) {
	cases := map[string]bool{
		"":                   true,
		"// a comment":        true,
		"package parse":       true,
		"import \"strings\"":  false,
		"func Foo() {}":       false,
	}
	for line, want := range cases {
		if got := IsSkippableLine(line); got != want {
			t.Errorf("IsSkippableLine(%q) = %v, want %v", line, got, want)
		}
	}
}
