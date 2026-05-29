//ff:func feature=chain type=util control=sequence
//ff:what test: TestCheckedString
package chain

import "testing"

func TestCheckedString(t *testing.T) {
	// empty map → empty string
	if got := checkedString(map[string]string{}); got != "" {
		t.Errorf("empty: got %q, want %q", got, "")
	}
	// sorted key=value pairs
	got := checkedString(map[string]string{"llm": "gpt", "hash": "abc"})
	if got != "hash=abc llm=gpt" {
		t.Errorf("got %q, want %q", got, "hash=abc llm=gpt")
	}
}
