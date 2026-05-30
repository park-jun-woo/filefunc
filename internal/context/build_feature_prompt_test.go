//ff:func feature=context type=formatter control=sequence
//ff:what test: TestBuildFeaturePrompt
package context

import (
	"encoding/json"
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestBuildFeaturePrompt(t *testing.T) {
	cb := &model.Codebook{
		Required: map[string]map[string]string{
			"feature": {"validate": "검증", "chain": "추적"},
		},
	}
	out := BuildFeaturePrompt("how to validate", cb)
	if out == "" {
		t.Fatal("BuildFeaturePrompt returned empty string")
	}
	var got map[string]interface{}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
	if got["question"] != "how to validate" {
		t.Errorf("question = %v, want %q", got["question"], "how to validate")
	}
	if _, ok := got["features"]; !ok {
		t.Error("output missing features key")
	}
	if _, ok := got["task"]; !ok {
		t.Error("output missing task key")
	}
	if _, ok := got["format"]; !ok {
		t.Error("output missing format key")
	}

	// empty codebook feature map still yields valid JSON
	empty := &model.Codebook{Required: map[string]map[string]string{}}
	if out := BuildFeaturePrompt("q", empty); out == "" {
		t.Error("BuildFeaturePrompt with empty codebook returned empty string")
	}

	// nil feature map (missing "feature" key) — features marshals as null, still valid
	noFeat := &model.Codebook{Required: map[string]map[string]string{"type": {"rule": "x"}}}
	if out := BuildFeaturePrompt("q", noFeat); out == "" {
		t.Error("BuildFeaturePrompt with no feature key returned empty string")
	}
}
