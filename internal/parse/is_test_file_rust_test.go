//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestIsTestFileRust
package parse

import "testing"

func TestIsTestFileRust(t *testing.T) {
	cases := []struct {
		name string
		path string
		src  string
		want bool
	}{
		{"tests dir nested", "crate/tests/foo.rs", "fn f(){}", true},
		{"benches dir nested", "crate/benches/b.rs", "fn f(){}", true},
		{"tests dir prefix", "tests/foo.rs", "fn f(){}", true},
		{"benches dir prefix", "benches/b.rs", "fn f(){}", true},
		{"cfg test attr", "src/lib.rs", "#[cfg(test)]\nmod t {}", true},
		{"test attr", "src/lib.rs", "#[test]\nfn t(){}", true},
		{"plain source", "src/lib.rs", "fn f(){}", false},
	}
	for _, c := range cases {
		got := isTestFileRust(c.path, []byte(c.src))
		if got != c.want {
			t.Errorf("%s: isTestFileRust(%q) = %v, want %v", c.name, c.path, got, c.want)
		}
	}
}
