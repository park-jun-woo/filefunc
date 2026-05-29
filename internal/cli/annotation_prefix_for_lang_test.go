//ff:func feature=cli type=util control=sequence
//ff:what test: TestAnnotationPrefixForLang
package cli

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestAnnotationPrefixForLang(t *testing.T) {
	if got := AnnotationPrefixForLang(&model.PythonFile{}); got != "# ff:" {
		t.Errorf("python = %q, want %q", got, "# ff:")
	}
	if got := AnnotationPrefixForLang(&model.TypeScriptFile{}); got != "//ff:" {
		t.Errorf("typescript = %q, want %q", got, "//ff:")
	}
	if got := AnnotationPrefixForLang(&model.GoFile{}); got != "//ff:" {
		t.Errorf("go = %q, want %q", got, "//ff:")
	}
}
