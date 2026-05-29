//ff:func feature=validate type=util control=iteration dimension=1
//ff:what test: TestCheckNeed
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckNeed(t *testing.T) {
	full := &model.GoFile{
		Funcs: []string{"F"},
		Annotation: &model.Annotation{
			Func: map[string]string{"control": "iteration", "dimension": "1"},
			Type: map[string]string{"feature": "validate"},
			What: "does a thing",
		},
	}
	empty := &model.GoFile{}

	cases := []struct {
		name string
		sf   model.SourceFile
		need string
		want bool
	}{
		{"func-present", full, "ff:func", true},
		{"func-absent", empty, "ff:func", false},
		{"type-present", full, "ff:type", true},
		{"what-present", full, "ff:what", true},
		{"control-present", full, "control", true},
		{"control-nil-ann", empty, "control", false},
		{"dimension-present", full, "dimension", true},
		{"companion-present", full, "companion", true},
		{"companion-absent", empty, "companion", false},
		{"unknown-need", full, "bogus", false},
	}

	for _, c := range cases {
		if got := checkNeed(c.sf, c.need); got != c.want {
			t.Errorf("%s: checkNeed(%q) = %v, want %v", c.name, c.need, got, c.want)
		}
	}
}
