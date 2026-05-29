//ff:func feature=cli type=command control=sequence
//ff:what test: TestExecute
package cli

import (
	"io"
	"testing"
)

func TestExecute(t *testing.T) {
	rootCmd.SetArgs([]string{})
	rootCmd.SetOut(io.Discard)
	rootCmd.SetErr(io.Discard)
	if err := Execute(); err != nil {
		t.Errorf("Execute() = %v, want nil", err)
	}
}
