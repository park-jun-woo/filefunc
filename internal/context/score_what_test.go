//ff:func feature=context type=command control=sequence
//ff:what test: TestScoreWhat
package context

import (
	"errors"
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestScoreWhat(t *testing.T) {
	files := []model.SourceFile{
		&model.GoFile{Funcs: []string{"Foo"}, Annotation: &model.Annotation{What: "foo"}},
		// nil annotation → what stays empty
		&model.GoFile{Funcs: []string{"Bar"}, Annotation: nil},
	}

	// both score 0.90 ≥ rate → kept
	kept, scores, removed, err := ScoreWhat(files, "task", 0.5, func(string) (string, error) { return "0.90", nil })
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(kept) != 2 || removed != 0 || scores[0] != 0.90 {
		t.Errorf("kept=%d removed=%d scores=%v", len(kept), removed, scores)
	}

	// empty score response → s=0.0 < rate → removed
	kept, _, removed, err = ScoreWhat(files[:1], "task", 0.5, func(string) (string, error) { return "no score", nil })
	if err != nil || len(kept) != 0 || removed != 1 {
		t.Errorf("empty-score: kept=%d removed=%d err=%v", len(kept), removed, err)
	}

	// generate error propagates
	if _, _, _, err := ScoreWhat(files[:1], "task", 0.5,
		func(string) (string, error) { return "", errors.New("boom") }); err == nil {
		t.Error("expected generate error")
	}
}
