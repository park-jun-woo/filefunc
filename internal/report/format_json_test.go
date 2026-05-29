//ff:func feature=report type=util control=sequence
//ff:what test: TestFormatJSON
package report

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestFormatJSON(t *testing.T) {
	// nil violations → empty JSON array
	var buf bytes.Buffer
	if err := FormatJSON(&buf, nil); err != nil {
		t.Fatalf("nil: %v", err)
	}
	var empty []model.Violation
	if err := json.Unmarshal(buf.Bytes(), &empty); err != nil {
		t.Fatalf("nil unmarshal: %v", err)
	}
	if len(empty) != 0 {
		t.Errorf("nil: expected empty array, got %d", len(empty))
	}

	// non-empty violations round-trip
	var buf2 bytes.Buffer
	vs := []model.Violation{{File: "a.go", Rule: "F1", Level: "ERROR", Message: "msg"}}
	if err := FormatJSON(&buf2, vs); err != nil {
		t.Fatalf("violations: %v", err)
	}
	var got []model.Violation
	if err := json.Unmarshal(buf2.Bytes(), &got); err != nil {
		t.Fatalf("violations unmarshal: %v", err)
	}
	if len(got) != 1 || got[0].Rule != "F1" || got[0].File != "a.go" {
		t.Errorf("violations: got %+v", got)
	}
}
