//ff:func feature=context type=formatter control=sequence
//ff:what test: TestFormatResult
package context

import (
	"bytes"
	"strings"
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestFormatResult(t *testing.T) {
	// non-empty: with score and annotation, plus one with nil annotation
	files := []model.SourceFile{
		&model.GoFile{Funcs: []string{"Foo"}, Annotation: &model.Annotation{What: "does foo"}},
		&model.GoFile{Path: "bar.go", Annotation: nil},
	}
	var buf bytes.Buffer
	FormatResult(&buf, files, map[int]float64{0: 0.5})
	out := buf.String()
	if !strings.Contains(out, "Foo [0.50]") || !strings.Contains(out, `what="does foo"`) {
		t.Errorf("missing scored entry, got:\n%s", out)
	}
	if !strings.Contains(out, "bar.go [0.00]") {
		t.Errorf("missing nil-annotation entry, got:\n%s", out)
	}

	// nil scores map → all zero
	var buf2 bytes.Buffer
	FormatResult(&buf2, files, nil)
	if !strings.Contains(buf2.String(), "Foo [0.00]") {
		t.Errorf("nil scores: got:\n%s", buf2.String())
	}

	// empty result
	var buf3 bytes.Buffer
	FormatResult(&buf3, nil, nil)
	if !strings.Contains(buf3.String(), "(no results)") {
		t.Errorf("empty: expected (no results), got:\n%s", buf3.String())
	}
}
