//ff:func feature=validate type=util control=sequence
//ff:what test: TestParseRuffLine
package validate

import "testing"

func TestParseRuffLine(t *testing.T) {
	// standard ruff line → file and "ruff RULE message"
	file, msg := parseRuffLine("app/main.py:10:5: F401 unused import")
	if file != "app/main.py" {
		t.Errorf("file: got %q, want %q", file, "app/main.py")
	}
	if msg != "ruff F401 unused import" {
		t.Errorf("msg: got %q", msg)
	}

	// line with no colon → file is whole line, msg split on first space
	file2, msg2 := parseRuffLine("error something")
	if file2 != "error something" {
		t.Errorf("no-colon file: got %q, want %q", file2, "error something")
	}
	if msg2 != "ruff something" {
		t.Errorf("no-colon msg: got %q", msg2)
	}

	// single token line → file is whole, msg falls back to "ruff: line"
	file3, msg3 := parseRuffLine("oneword")
	if file3 != "oneword" {
		t.Errorf("single file: got %q, want %q", file3, "oneword")
	}
	if msg3 != "ruff: oneword" {
		t.Errorf("single msg: got %q", msg3)
	}
}
