//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestDetectControl
package parse

import "testing"

func TestDetectControl(t *testing.T) {
	cases := map[string]string{
		"testdata/detect_selection.go": "selection",
		"testdata/detect_iteration.go": "iteration",
		"testdata/detect_sequence.go":  "sequence",
		"testdata/detect_init_only.go": "sequence",
		"testdata/does_not_exist.go":   "sequence",
	}
	for path, want := range cases {
		if got := DetectControl(path); got != want {
			t.Errorf("DetectControl(%q) = %q, want %q", path, got, want)
		}
	}
}
