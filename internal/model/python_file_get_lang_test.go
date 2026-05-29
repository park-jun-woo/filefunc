//ff:func feature=parse type=model control=sequence
//ff:what test: TestPythonFileGetLang
package model

import "testing"

func TestPythonFileGetLang(t *testing.T) {
	if got := (&PythonFile{}).GetLang(); got != "python" {
		t.Errorf("GetLang = %q, want %q", got, "python")
	}
}
