//ff:func feature=chain type=util control=sequence
//ff:what test: TestExtractCallsForFile
package chain

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestExtractCallsForFile(t *testing.T) {
	pf := &model.PythonFile{
		Module: "myapp.service",
		Path:   "myapp/service.py",
		Funcs:  []string{"handle"},
		Calls:  []string{"myapp.utils.validate", "myapp.utils.log_error"},
	}

	calls, err := extractCallsForFile(pf, "", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(calls) != 2 {
		t.Fatalf("calls = %v, want 2 items", calls)
	}
	if calls[0] != "myapp.utils.validate" {
		t.Errorf("calls[0] = %s, want myapp.utils.validate", calls[0])
	}
	if calls[1] != "myapp.utils.log_error" {
		t.Errorf("calls[1] = %s, want myapp.utils.log_error", calls[1])
	}

	// go case: real file path → parse.ExtractCalls runs
	gf := &model.GoFile{Package: "testdata", Path: "testdata/caller.go", Funcs: []string{"Caller"}}
	if _, err := extractCallsForFile(gf, "github.com/nonexistent", map[string]string{"HelperA": "testdata", "HelperB": "testdata"}); err != nil {
		t.Errorf("go case: unexpected error: %v", err)
	}

	// python case but wrong concrete type → type assertion fails → nil, nil
	if got, err := extractCallsForFile(langStub{GoFile: &model.GoFile{}, lang: "python"}, "", nil); got != nil || err != nil {
		t.Errorf("python !ok: got %v, %v; want nil, nil", got, err)
	}

	// typescript case but wrong concrete type → type assertion fails → nil, nil
	if got, err := extractCallsForFile(langStub{GoFile: &model.GoFile{}, lang: "typescript"}, "", nil); got != nil || err != nil {
		t.Errorf("typescript !ok: got %v, %v; want nil, nil", got, err)
	}

	// unknown lang → default → nil, nil
	if got, err := extractCallsForFile(langStub{GoFile: &model.GoFile{}, lang: "ruby"}, "", nil); got != nil || err != nil {
		t.Errorf("default: got %v, %v; want nil, nil", got, err)
	}
}
