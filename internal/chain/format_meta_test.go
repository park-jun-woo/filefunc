//ff:func feature=chain type=util control=iteration dimension=1
//ff:what test: TestFormatMeta
package chain

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestFormatMeta(t *testing.T) {
	// no meta flags → empty
	if got := formatMeta("x", nil, map[string]model.SourceFile{}); got != "" {
		t.Errorf("no flags should be empty, got %q", got)
	}
	// nil fileMap → empty
	if got := formatMeta("x", map[string]bool{"what": true}, nil); got != "" {
		t.Errorf("nil fileMap should be empty, got %q", got)
	}
	// name not found → empty
	if got := formatMeta("missing", map[string]bool{"what": true}, map[string]model.SourceFile{}); got != "" {
		t.Errorf("missing name should be empty, got %q", got)
	}
	// nil annotation → empty
	fm := map[string]model.SourceFile{"a": &model.GoFile{Annotation: nil}}
	if got := formatMeta("a", map[string]bool{"what": true}, fm); got != "" {
		t.Errorf("nil annotation should be empty, got %q", got)
	}

	fileMap := map[string]model.SourceFile{
		"a": &model.GoFile{Annotation: &model.Annotation{
			Func:    map[string]string{"feature": "chain"},
			What:    "does a thing",
			Why:     "because",
			Checked: map[string]string{"llm": "m", "hash": "abcd"},
		}},
	}

	out := formatMeta("a", map[string]bool{"meta": true, "what": true, "why": true, "checked": true}, fileMap)
	for _, want := range []string{"feature=chain", `what="does a thing"`, `why="because"`, "checked="} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %q", want, out)
		}
	}
	if !strings.HasPrefix(out, " (") || !strings.HasSuffix(out, ")") {
		t.Errorf("bad wrapping: %q", out)
	}

	// flags set but annotation has no matching fields → empty parts
	empty := map[string]model.SourceFile{"b": &model.GoFile{Annotation: &model.Annotation{}}}
	if got := formatMeta("b", map[string]bool{"what": true, "why": true, "checked": true}, empty); got != "" {
		t.Errorf("empty parts should be empty, got %q", got)
	}
}
