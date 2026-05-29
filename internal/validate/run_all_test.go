//ff:func feature=validate type=util control=sequence
//ff:what test: RunAll runs all rules over files and returns violations
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
	"github.com/park-jun-woo/filefunc/internal/parse"
)

func TestRunAll(t *testing.T) {
	gf, err := parse.ParseGoFile("testdata/clean.go")
	if err != nil {
		t.Fatal(err)
	}
	// clean file → no violations
	if v := RunAll([]model.SourceFile{gf}, nil); len(v) != 0 {
		t.Errorf("clean file: expected no violations, got %v", v)
	}
	// empty input → empty result
	if v := RunAll(nil, nil); len(v) != 0 {
		t.Errorf("empty input: expected no violations, got %v", v)
	}
}
