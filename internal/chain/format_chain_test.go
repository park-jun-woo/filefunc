//ff:func feature=chain type=util control=sequence
//ff:what test: TestFormatChain
package chain

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestFormatChain(t *testing.T) {
	results := []ChonResult{
		{Name: "pkg.Sibling", Chon: 1, Rel: "calls"},   // same pkg → short display
		{Name: "other.Far", Chon: 2, Rel: "co-called"}, // cross pkg → full display
	}
	scores := map[int]float64{1: 0.42}

	var b strings.Builder
	FormatChain(&b, "pkg.Start", results, nil, nil, scores, 1)
	out := b.String()

	if !strings.Contains(out, "Start") {
		t.Errorf("missing start name: %q", out)
	}
	if !strings.Contains(out, "1촌 calls: Sibling") {
		t.Errorf("missing same-pkg result: %q", out)
	}
	if !strings.Contains(out, "2촌 co-called: other.Far") {
		t.Errorf("missing cross-pkg result: %q", out)
	}
	if !strings.Contains(out, "[0.42]") {
		t.Errorf("missing score suffix: %q", out)
	}
	if !strings.Contains(out, "filtered by rate") {
		t.Errorf("missing removed notice: %q", out)
	}

	// empty results path
	var b2 strings.Builder
	FormatChain(&b2, "pkg.Start", nil, nil, nil, nil, 0)
	if !strings.Contains(b2.String(), "(no relations found)") {
		t.Errorf("missing no-relations notice: %q", b2.String())
	}

	// meta path with annotation
	fileMap := map[string]model.SourceFile{
		"pkg.Start": &model.GoFile{Annotation: &model.Annotation{What: "starts"}},
	}
	var b3 strings.Builder
	FormatChain(&b3, "pkg.Start", nil, map[string]bool{"what": true}, fileMap, nil, 0)
	if !strings.Contains(b3.String(), `what="starts"`) {
		t.Errorf("missing meta what: %q", b3.String())
	}
}
