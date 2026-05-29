//ff:func feature=context type=command control=sequence
//ff:what test: TestScoreBody
package context

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestScoreBody(t *testing.T) {
	dir := t.TempDir()
	withFunc := filepath.Join(dir, "foo.go")
	noFunc := filepath.Join(dir, "typ.go")
	if err := os.WriteFile(withFunc, []byte("package p\n\nfunc Foo() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(noFunc, []byte("package p\n\ntype T struct{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mk := func(path string) model.SourceFile { return &model.GoFile{Path: path} }

	// missing file → warn + removed; empty body → removed; func file → kept
	files := []model.SourceFile{mk(filepath.Join(dir, "gone.go")), mk(noFunc), mk(withFunc)}
	kept, scores, removed, err := ScoreBody(files, "task", 0.5, func(string) (string, error) { return "0.90", nil })
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(kept) != 1 || scores[0] != 0.90 || removed != 2 {
		t.Errorf("kept=%d scores=%v removed=%d, want 1 / {0:0.9} / 2", len(kept), scores, removed)
	}

	// score below rate → removed, none kept
	kept, _, removed, err = ScoreBody([]model.SourceFile{mk(withFunc)}, "task", 0.5,
		func(string) (string, error) { return "0.10", nil })
	if err != nil || len(kept) != 0 || removed != 1 {
		t.Errorf("below-rate: kept=%d removed=%d err=%v", len(kept), removed, err)
	}

	// generate error propagates
	if _, _, _, err := ScoreBody([]model.SourceFile{mk(withFunc)}, "task", 0.5,
		func(string) (string, error) { return "", errors.New("boom") }); err == nil {
		t.Error("expected generate error")
	}
}
