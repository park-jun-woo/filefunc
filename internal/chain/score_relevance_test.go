//ff:func feature=chain type=loader control=sequence
//ff:what test: TestScoreRelevance
package chain

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestScoreRelevance(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":[{"index":0,"score":0.5}]}`))
	}))
	defer srv.Close()

	results := []ChonResult{
		{Name: "pkg.A", Chon: 1},
		{Name: "pkg.B", Chon: 2},
	}
	scores, err := ScoreRelevance(results, "q", srv.URL, "m", nil)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if _, ok := scores[0]; ok {
		t.Errorf("chon=1 should be skipped, got score for index 0")
	}
	if scores[1] != 0.5 {
		t.Errorf("index 1 score = %v, want 0.5", scores[1])
	}

	// error propagation from scorer
	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer errSrv.Close()
	if _, err := ScoreRelevance(results, "q", errSrv.URL, "m", nil); err == nil {
		t.Errorf("expected error when scorer fails")
	}
}
