//ff:func feature=chain type=util control=sequence
//ff:what test: TestBuildScoreInput
package chain

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestBuildScoreInput(t *testing.T) {
	fileMap := map[string]model.SourceFile{
		"pkg.NoAnn":     &model.GoFile{},
		"pkg.EmptyWhat": &model.GoFile{Annotation: &model.Annotation{What: ""}},
		"pkg.HasWhat":   &model.GoFile{Annotation: &model.Annotation{What: "does a thing"}},
	}

	// missing from map → display name only
	if got := BuildScoreInput("pkg.Missing", fileMap); got != "Missing" {
		t.Errorf("missing: got %q, want %q", got, "Missing")
	}
	// nil annotation → display name only
	if got := BuildScoreInput("pkg.NoAnn", fileMap); got != "NoAnn" {
		t.Errorf("no ann: got %q, want %q", got, "NoAnn")
	}
	// empty what → display name only
	if got := BuildScoreInput("pkg.EmptyWhat", fileMap); got != "EmptyWhat" {
		t.Errorf("empty what: got %q, want %q", got, "EmptyWhat")
	}
	// has what → "Name: what"
	if got := BuildScoreInput("pkg.HasWhat", fileMap); got != "HasWhat: does a thing" {
		t.Errorf("has what: got %q, want %q", got, "HasWhat: does a thing")
	}
}
