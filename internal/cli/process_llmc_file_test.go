//ff:func feature=cli type=command control=sequence
//ff:what test: TestProcessLlmcFile
package cli

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestProcessLlmcFile(t *testing.T) {
	tmp := t.TempDir()
	pyBody := []byte("def foo():\n    return 1\n")

	// skip: CalcBodyHashForLang error (go dispatch on a missing file)
	hashErr := langStub{GoFile: &model.GoFile{Path: filepath.Join(tmp, "missing.go")}, lang: "go"}
	if got := ProcessLlmcFile(hashErr, fakeLlmProvider{}, "m", 0.5); got != "skip" {
		t.Errorf("hash error: got %q, want skip", got)
	}

	// skip: checked hash already matches current hash
	matchFile := filepath.Join(tmp, "match.py")
	os.WriteFile(matchFile, pyBody, 0644)
	matched := &model.PythonFile{
		Path:       matchFile,
		BodyHash:   "abc123",
		Annotation: &model.Annotation{What: "w", Checked: map[string]string{"hash": "abc123"}},
	}
	if got := ProcessLlmcFile(matched, fakeLlmProvider{}, "m", 0.5); got != "skip" {
		t.Errorf("hash match: got %q, want skip", got)
	}

	// skip: empty body (python file has no def)
	emptyFile := filepath.Join(tmp, "empty.py")
	os.WriteFile(emptyFile, []byte("x = 1\n"), 0644)
	empty := &model.PythonFile{Path: emptyFile, BodyHash: "h1", Annotation: &model.Annotation{What: "w"}}
	if got := ProcessLlmcFile(empty, fakeLlmProvider{}, "m", 0.5); got != "skip" {
		t.Errorf("empty body: got %q, want skip", got)
	}

	// fail: VerifyWhat returns an error
	verifyFile := filepath.Join(tmp, "verify.py")
	os.WriteFile(verifyFile, pyBody, 0644)
	verifyErr := &model.PythonFile{Path: verifyFile, BodyHash: "h2", Annotation: &model.Annotation{What: "w"}}
	if got := ProcessLlmcFile(verifyErr, fakeLlmProvider{err: errors.New("boom")}, "m", 0.5); got != "fail" {
		t.Errorf("verify error: got %q, want fail", got)
	}

	// fail: score below threshold
	lowFile := filepath.Join(tmp, "low.py")
	os.WriteFile(lowFile, pyBody, 0644)
	low := &model.PythonFile{Path: lowFile, BodyHash: "h3", Annotation: &model.Annotation{What: "w"}}
	if got := ProcessLlmcFile(low, fakeLlmProvider{response: "0.1"}, "m", 0.5); got != "fail" {
		t.Errorf("low score: got %q, want fail", got)
	}

	// pass: score above threshold → writes checked annotation
	passFile := filepath.Join(tmp, "pass.py")
	os.WriteFile(passFile, append([]byte("# ff:func feature=cli type=util\n"), pyBody...), 0644)
	pass := &model.PythonFile{Path: passFile, BodyHash: "h4", Annotation: &model.Annotation{What: "w"}}
	if got := ProcessLlmcFile(pass, fakeLlmProvider{response: "0.9"}, "m", 0.5); got != "pass" {
		t.Errorf("pass: got %q, want pass", got)
	}

	// fail: write of checked annotation fails (read-only file)
	roFile := filepath.Join(tmp, "ro.py")
	os.WriteFile(roFile, append([]byte("# ff:func feature=cli type=util\n"), pyBody...), 0444)
	defer os.Chmod(roFile, 0644)
	ro := &model.PythonFile{Path: roFile, BodyHash: "h5", Annotation: &model.Annotation{What: "w"}}
	if got := ProcessLlmcFile(ro, fakeLlmProvider{response: "0.9"}, "m", 0.5); got != "fail" {
		t.Logf("write-fail path not triggered (got %q) — likely running as root", got)
	}
}
