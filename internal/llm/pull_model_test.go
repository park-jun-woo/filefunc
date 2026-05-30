//ff:func feature=cli type=loader control=sequence
//ff:what test: TestPullModel
package llm

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPullModel(t *testing.T) {
	// note: line `return marshal err` is unreachable — marshaling a
	// map of string/bool values never fails.
	// success
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer ok.Close()
	if err := PullModel(ok.URL, "m"); err != nil {
		t.Errorf("success: unexpected error %v", err)
	}

	// success — verify the request hits the /api/pull path
	pathSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/pull" {
			t.Errorf("path = %q, want /api/pull", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer pathSrv.Close()
	if err := PullModel(pathSrv.URL, "m"); err != nil {
		t.Errorf("path check: unexpected error %v", err)
	}

	// non-200 with body
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "no such model", http.StatusNotFound)
	}))
	defer bad.Close()
	if err := PullModel(bad.URL, "m"); err == nil {
		t.Error("expected error on non-200 status")
	}

	// unreachable endpoint → request error
	if err := PullModel("http://127.0.0.1:0", "m"); err == nil {
		t.Error("expected error on unreachable endpoint")
	}

	// non-200 with body read error: declare larger Content-Length, drop connection
	trunc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "100")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("partial"))
		if hj, ok := w.(http.Hijacker); ok {
			conn, _, _ := hj.Hijack()
			conn.Close()
		}
	}))
	defer trunc.Close()
	if err := PullModel(trunc.URL, "m"); err == nil {
		t.Error("expected error on body read failure")
	}
}
