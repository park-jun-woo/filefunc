//ff:func feature=parse type=util control=sequence
//ff:what test: TestWrapTsAstError
package parse

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
)

func TestWrapTsAstError(t *testing.T) {
	plain := wrapTsAstError(errors.New("boom"))
	if plain == nil || !strings.Contains(plain.Error(), "ts_ast.js exec") {
		t.Fatalf("plain error = %v, want contain ts_ast.js exec", plain)
	}

	var moduleEE *exec.ExitError
	_, err := exec.Command("sh", "-c", "echo MODULE_NOT_FOUND 1>&2; exit 1").Output()
	if !errors.As(err, &moduleEE) {
		t.Fatalf("expected ExitError, got %v", err)
	}
	got := wrapTsAstError(moduleEE)
	if !strings.Contains(got.Error(), "npm install typescript") {
		t.Errorf("module error = %q, want npm install hint", got.Error())
	}

	var otherEE *exec.ExitError
	_, err = exec.Command("sh", "-c", "echo some other failure 1>&2; exit 1").Output()
	if !errors.As(err, &otherEE) {
		t.Fatalf("expected ExitError, got %v", err)
	}
	got = wrapTsAstError(otherEE)
	if !strings.Contains(got.Error(), "ts_ast.js failed: some other failure") {
		t.Errorf("other error = %q, want ts_ast.js failed", got.Error())
	}
}
