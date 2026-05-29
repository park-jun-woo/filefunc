//ff:func feature=cli type=loader control=sequence
//ff:what test: TestModelExists
package llm

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestModelExists(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"models":[{"name":"llama3"},{"name":"qwen:0.6b"}]}`))
	}))
	defer srv.Close()

	if !ModelExists(srv.URL, "llama3") {
		t.Error("exact match should be found")
	}
	if !ModelExists(srv.URL, "qwen") {
		t.Error("prefix match should be found")
	}
	if ModelExists(srv.URL, "missing") {
		t.Error("absent model should not be found")
	}

	// invalid JSON body
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`not json`))
	}))
	defer bad.Close()
	if ModelExists(bad.URL, "x") {
		t.Error("invalid JSON should yield false")
	}

	// unreachable endpoint → http.Get error
	if ModelExists("http://127.0.0.1:0", "x") {
		t.Error("unreachable endpoint should yield false")
	}

	// body read error: declare larger Content-Length, then drop the connection
	trunc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "100")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("partial"))
		if hj, ok := w.(http.Hijacker); ok {
			conn, _, _ := hj.Hijack()
			conn.Close()
		}
	}))
	defer trunc.Close()
	if ModelExists(trunc.URL, "x") {
		t.Error("body read error should yield false")
	}
}
