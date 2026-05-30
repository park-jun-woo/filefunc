//ff:func feature=parse type=model control=sequence
//ff:what test: TestJavaFileGetLang
package model

import "testing"

func TestJavaFileGetLang(t *testing.T) {
	if got := (&JavaFile{}).GetLang(); got != "java" {
		t.Errorf("GetLang = %q, want java", got)
	}
}
