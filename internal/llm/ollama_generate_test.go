//ff:func feature=cli type=command control=sequence
//ff:what test: TestOllamaProviderGenerate
package llm

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOllamaProviderGenerate(t *testing.T) {
	// note: line `return "", err` after json.Marshal is unreachable —
	// marshaling a struct of string/bool fields never fails.
	// success
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"response":"hello"}`))
	}))
	defer ok.Close()
	got, err := (&OllamaProvider{Endpoint: ok.URL, Model: "m"}).Generate("hi")
	if err != nil || got != "hello" {
		t.Errorf("success: got %q, %v; want hello, nil", got, err)
	}

	// success with empty response field → empty string, no error
	emptyResp := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"response":""}`))
	}))
	defer emptyResp.Close()
	if got, err := (&OllamaProvider{Endpoint: emptyResp.URL, Model: "m"}).Generate("hi"); err != nil || got != "" {
		t.Errorf("empty response: got %q, %v; want \"\", nil", got, err)
	}

	// non-200 status
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer bad.Close()
	if _, err := (&OllamaProvider{Endpoint: bad.URL, Model: "m"}).Generate("hi"); err == nil {
		t.Error("expected error on non-200 status")
	}

	// invalid JSON
	junk := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`not json`))
	}))
	defer junk.Close()
	if _, err := (&OllamaProvider{Endpoint: junk.URL, Model: "m"}).Generate("hi"); err == nil {
		t.Error("expected error on invalid JSON")
	}

	// unreachable endpoint → request error
	if _, err := (&OllamaProvider{Endpoint: "http://127.0.0.1:0", Model: "m"}).Generate("hi"); err == nil {
		t.Error("expected error on unreachable endpoint")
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
	if _, err := (&OllamaProvider{Endpoint: trunc.URL, Model: "m"}).Generate("hi"); err == nil {
		t.Error("expected error on body read failure")
	}
}
