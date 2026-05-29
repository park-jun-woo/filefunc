//ff:func feature=context type=command control=sequence
//ff:what test: TestRunPipeline
package context

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestRunPipeline(t *testing.T) {
	files := []model.SourceFile{
		&model.GoFile{Funcs: []string{"Foo"}, Path: "foo.go",
			Annotation: &model.Annotation{What: "foo", Func: map[string]string{"feature": "validate"}}},
	}
	okGen := func(string) (string, error) { return "0.90", nil }

	// search path, depth 2 → no LLM
	var b1 bytes.Buffer
	if err := RunPipeline(&b1, files, PipelineConfig{Search: "feature=validate", Depth: 2}); err != nil {
		t.Fatalf("search path: %v", err)
	}
	if !strings.Contains(b1.String(), "[1/4] search filter") || !strings.Contains(b1.String(), "Foo") {
		t.Errorf("search output:\n%s", b1.String())
	}

	// feature selection returns features, depth 2
	var b2 bytes.Buffer
	cfg := PipelineConfig{Prompt: "p", Depth: 2, Codebook: &model.Codebook{},
		Generate: func(string) (string, error) { return `["validate"]`, nil }}
	if err := RunPipeline(&b2, files, cfg); err != nil {
		t.Fatalf("feature path: %v", err)
	}
	if !strings.Contains(b2.String(), "feature selection: validate") {
		t.Errorf("feature output:\n%s", b2.String())
	}

	// feature selection returns none
	var b3 bytes.Buffer
	none := PipelineConfig{Prompt: "p", Depth: 2, Codebook: &model.Codebook{},
		Generate: func(string) (string, error) { return `[]`, nil }}
	if err := RunPipeline(&b3, files, none); err != nil {
		t.Fatalf("none path: %v", err)
	}
	if !strings.Contains(b3.String(), "(none)") {
		t.Errorf("none output:\n%s", b3.String())
	}

	// SelectFeature error
	errGen := func(string) (string, error) { return "", errors.New("boom") }
	if err := RunPipeline(&bytes.Buffer{}, files,
		PipelineConfig{Prompt: "p", Depth: 2, Codebook: &model.Codebook{}, Generate: errGen}); err == nil {
		t.Error("expected feature selection error")
	}

	// depth 3 → ScoreWhat
	var b4 bytes.Buffer
	d3 := PipelineConfig{Search: "feature=validate", Depth: 3, WhatRate: 0.5, Generate: okGen}
	if err := RunPipeline(&b4, files, d3); err != nil {
		t.Fatalf("depth3: %v", err)
	}
	if !strings.Contains(b4.String(), "[3/4] what scoring") {
		t.Errorf("depth3 output:\n%s", b4.String())
	}

	// depth 3 ScoreWhat error
	if err := RunPipeline(&bytes.Buffer{}, files,
		PipelineConfig{Search: "feature=validate", Depth: 3, Generate: errGen}); err == nil {
		t.Error("expected what scoring error")
	}

	// depth 4 → ScoreBody (file path missing → warn+remove, still nil error)
	var b5 bytes.Buffer
	d4 := PipelineConfig{Search: "feature=validate", Depth: 4, WhatRate: 0.5, BodyRate: 0.5, Generate: okGen}
	if err := RunPipeline(&b5, files, d4); err != nil {
		t.Fatalf("depth4: %v", err)
	}
	if !strings.Contains(b5.String(), "[4/4] body scoring") {
		t.Errorf("depth4 output:\n%s", b5.String())
	}

	// depth 4 ScoreBody error: real file on disk so body extracts, generate errors
	dir := t.TempDir()
	fpath := filepath.Join(dir, "foo.go")
	if err := os.WriteFile(fpath, []byte("package p\n\nfunc Foo() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	realFiles := []model.SourceFile{
		&model.GoFile{Funcs: []string{"Foo"}, Path: fpath,
			Annotation: &model.Annotation{What: "foo", Func: map[string]string{"feature": "validate"}}},
	}
	// succeed for what scoring (call 1), fail for body scoring (call 2)
	calls := 0
	splitGen := func(string) (string, error) {
		calls++
		if calls == 1 {
			return "0.90", nil
		}
		return "", errors.New("body boom")
	}
	d4err := PipelineConfig{Search: "feature=validate", Depth: 4, WhatRate: 0.5, BodyRate: 0.5, Generate: splitGen}
	if err := RunPipeline(&bytes.Buffer{}, realFiles, d4err); err == nil {
		t.Error("expected body scoring error")
	}
}
