//ff:func feature=chain type=loader control=sequence
//ff:what test: TestCallVLLMScore
package chain

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCallVLLMScore(t *testing.T) {
	// success
	okSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":[{"index":0,"score":0.75}]}`))
	}))
	defer okSrv.Close()
	score, err := callVLLMScore(okSrv.URL, "m", "q", "d")
	if err != nil || score != 0.75 {
		t.Fatalf("ok: score=%v err=%v", score, err)
	}

	// multi-element data: only the first score is returned
	multiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":[{"index":0,"score":0.42},{"index":1,"score":0.9}]}`))
	}))
	defer multiSrv.Close()
	if score, err := callVLLMScore(multiSrv.URL, "m", "q", "d"); err != nil || score != 0.42 {
		t.Fatalf("multi: score=%v err=%v, want 0.42", score, err)
	}

	// non-200
	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer errSrv.Close()
	if _, err := callVLLMScore(errSrv.URL, "m", "q", "d"); err == nil {
		t.Errorf("expected error on non-200")
	}

	// empty data
	emptySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":[]}`))
	}))
	defer emptySrv.Close()
	if _, err := callVLLMScore(emptySrv.URL, "m", "q", "d"); err == nil {
		t.Errorf("expected error on empty data")
	}

	// bad json
	badSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`not json`))
	}))
	defer badSrv.Close()
	if _, err := callVLLMScore(badSrv.URL, "m", "q", "d"); err == nil {
		t.Errorf("expected error on bad json")
	}

	// connection error (unreachable endpoint)
	if _, err := callVLLMScore("http://127.0.0.1:0", "m", "q", "d"); err == nil {
		t.Errorf("expected error on unreachable endpoint")
	}

	// body read error: promise more bytes than delivered, then close
	truncSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hj, ok := w.(http.Hijacker)
		if !ok {
			t.Fatal("hijack unsupported")
		}
		conn, buf, _ := hj.Hijack()
		buf.WriteString("HTTP/1.1 200 OK\r\nContent-Length: 100\r\n\r\nshort")
		buf.Flush()
		conn.Close()
	}))
	defer truncSrv.Close()
	if _, err := callVLLMScore(truncSrv.URL, "m", "q", "d"); err == nil {
		t.Errorf("expected error on truncated body")
	}
}
