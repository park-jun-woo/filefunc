//ff:func feature=chain type=util control=sequence
//ff:what test: TestExtractCallsForFileNative
package chain

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestExtractCallsForFileNative(t *testing.T) {
	// csharp happy path
	cf := &model.CSharpFile{Path: "Service.cs", Calls: []string{"Util.Validate"}}
	if got, err := extractCallsForFile(cf, "", nil); err != nil || len(got) != 1 || got[0] != "Util.Validate" {
		t.Errorf("csharp: got %v, %v", got, err)
	}

	// java happy path
	jf := &model.JavaFile{Path: "Service.java", Calls: []string{"Util.validate"}}
	if got, err := extractCallsForFile(jf, "", nil); err != nil || len(got) != 1 || got[0] != "Util.validate" {
		t.Errorf("java: got %v, %v", got, err)
	}

	// rust happy path
	rf := &model.RustFile{Path: "service.rs", Calls: []string{"util::validate"}}
	if got, err := extractCallsForFile(rf, "", nil); err != nil || len(got) != 1 || got[0] != "util::validate" {
		t.Errorf("rust: got %v, %v", got, err)
	}

	// csharp case but wrong concrete type → type assertion fails → nil, nil
	if got, err := extractCallsForFile(langStub{GoFile: &model.GoFile{}, lang: "csharp"}, "", nil); got != nil || err != nil {
		t.Errorf("csharp !ok: got %v, %v; want nil, nil", got, err)
	}

	// java case but wrong concrete type → type assertion fails → nil, nil
	if got, err := extractCallsForFile(langStub{GoFile: &model.GoFile{}, lang: "java"}, "", nil); got != nil || err != nil {
		t.Errorf("java !ok: got %v, %v; want nil, nil", got, err)
	}

	// rust case but wrong concrete type → type assertion fails → nil, nil
	if got, err := extractCallsForFile(langStub{GoFile: &model.GoFile{}, lang: "rust"}, "", nil); got != nil || err != nil {
		t.Errorf("rust !ok: got %v, %v; want nil, nil", got, err)
	}
}
