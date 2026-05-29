//ff:func feature=parse type=util control=sequence
//ff:what test: TestBuildRustFile — RustResult → model.RustFile 변환 검증
package parse

import "testing"

func TestBuildRustFile(t *testing.T) {
	r := RustResult{
		Path:    "/proj/src/lib.rs",
		Module:  "geo",
		Funcs:   []string{"free_func"},
		Types:   []string{"Point", "Color"},
		Methods: []string{"dist"},
		Vars:    []string{"MAX"},
		Lines:   20,
		Control: "iteration",
	}
	rf := buildRustFile(r)
	if rf.GetLang() != "rust" {
		t.Errorf("GetLang = %q", rf.GetLang())
	}
	if rf.GetPackage() != "geo" {
		t.Errorf("GetPackage = %q", rf.GetPackage())
	}
	if len(rf.GetTypes()) != 2 {
		t.Errorf("GetTypes = %v, want 2", rf.GetTypes())
	}
	if len(rf.GetMethods()) != 1 {
		t.Errorf("GetMethods = %v, want 1", rf.GetMethods())
	}
	if len(rf.GetFuncs()) != 1 {
		t.Errorf("GetFuncs = %v, want 1", rf.GetFuncs())
	}
	if rf.GetHasInit() {
		t.Error("GetHasInit = true, want false")
	}
}
