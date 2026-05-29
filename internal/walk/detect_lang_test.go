//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestDetectLang
package walk

import "testing"

func TestDetectLang(t *testing.T) {
	cases := []struct {
		marker string
		want   string
	}{
		{"go.mod", "go"},
		{"setup.py", "python"},
		{"pyproject.toml", "python"},
		{"setup.cfg", "python"},
		{"tsconfig.json", "typescript"},
		{"", ""},
	}
	for _, c := range cases {
		dir := writeMarkerDir(t, c.marker)
		if got := DetectLang(dir); got != c.want {
			t.Errorf("DetectLang with %q = %q, want %q", c.marker, got, c.want)
		}
	}
}
