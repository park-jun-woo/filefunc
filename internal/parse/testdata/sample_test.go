package testdata

import "testing"

func TestCheckSample(t *testing.T) {
	if err := CheckSample(SampleParam{Name: "x"}); err != nil {
		t.Errorf("CheckSample returned error: %v", err)
	}
}
