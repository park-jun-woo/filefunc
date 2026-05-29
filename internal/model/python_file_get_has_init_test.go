//ff:func feature=parse type=model control=sequence
//ff:what test: TestPythonFileGetHasInit
package model

import "testing"

func TestPythonFileGetHasInit(t *testing.T) {
	if (&PythonFile{}).GetHasInit() {
		t.Error("GetHasInit should always be false for PythonFile")
	}
}
