//ff:func feature=validate type=util control=sequence
//ff:what test: selectGraph picks the language-specific validate graph
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestSelectGraph(t *testing.T) {
	if g := selectGraph(&model.PythonFile{}); g != PythonValidateGraph {
		t.Errorf("python: got %p, want PythonValidateGraph", g)
	}
	if g := selectGraph(&model.TypeScriptFile{}); g != TypeScriptValidateGraph {
		t.Errorf("typescript: got %p, want TypeScriptValidateGraph", g)
	}
	if g := selectGraph(&model.CSharpFile{}); g != CSharpValidateGraph {
		t.Errorf("csharp: got %p, want CSharpValidateGraph", g)
	}
	if g := selectGraph(&model.JavaFile{}); g != JavaValidateGraph {
		t.Errorf("java: got %p, want JavaValidateGraph", g)
	}
	if g := selectGraph(&model.RustFile{}); g != RustValidateGraph {
		t.Errorf("rust: got %p, want RustValidateGraph", g)
	}
	if g := selectGraph(&model.GoFile{}); g != ValidateGraph {
		t.Errorf("go (default): got %p, want ValidateGraph", g)
	}
}
