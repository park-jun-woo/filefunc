//ff:func feature=cli type=command control=sequence
//ff:what test: TestVerifyWhat
package llm

import (
	"errors"
	"testing"
)

func TestVerifyWhat(t *testing.T) {
	// success → parsed score
	got, err := VerifyWhat(fakeProvider{response: "0.9"}, "what", "body")
	if err != nil || got != 0.9 {
		t.Errorf("success: got %f, %v; want 0.9, nil", got, err)
	}

	// provider error propagates
	if _, err := VerifyWhat(fakeProvider{err: errors.New("boom")}, "w", "b"); err == nil {
		t.Error("expected error from provider")
	}

	// unparsable response → ParseScore error
	if _, err := VerifyWhat(fakeProvider{response: "nan-ish"}, "w", "b"); err == nil {
		t.Error("expected error from ParseScore")
	}
}
