//ff:func feature=context type=command control=sequence
//ff:what test: TestSelectFeature
package context

import (
	"errors"
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestSelectFeature(t *testing.T) {
	cb := &model.Codebook{
		Required: map[string]map[string]string{
			"feature": {"validate": "검증", "chain": "추적"},
		},
	}

	// generate error path
	if _, err := SelectFeature("q", cb, func(string) (string, error) {
		return "", errors.New("boom")
	}); err == nil {
		t.Error("expected error when generate fails")
	}

	// empty parse → nil, nil
	got, err := SelectFeature("q", cb, func(string) (string, error) {
		return "", nil
	})
	if err != nil || got != nil {
		t.Errorf("empty response: got %v, %v; want nil, nil", got, err)
	}

	// normal path
	got, err = SelectFeature("how to validate", cb, func(string) (string, error) {
		return `["validate"]`, nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0] != "validate" {
		t.Errorf("got %v, want [validate]", got)
	}
}
