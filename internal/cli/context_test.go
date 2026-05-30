//ff:func feature=cli type=command control=sequence
//ff:what test: TestOllamaGenerate
package cli

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOllamaGenerate(t *testing.T) {
	// success — also verify the request path the handler receives
	okSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/generate" {
			t.Errorf("path = %q, want /api/generate", r.URL.Path)
		}
		w.Write([]byte(`{"response":"hello"}`))
	}))
	defer okSrv.Close()
	out, err := ollamaGenerate(okSrv.URL, "m", "p")
	if err != nil || out != "hello" {
		t.Fatalf("ok: out=%q err=%v", out, err)
	}

	// success with empty response field → empty string, no error
	emptySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"response":""}`))
	}))
	defer emptySrv.Close()
	if out, err := ollamaGenerate(emptySrv.URL, "m", "p"); err != nil || out != "" {
		t.Errorf("empty response: out=%q err=%v, want \"\" nil", out, err)
	}

	// non-200
	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer errSrv.Close()
	if _, err := ollamaGenerate(errSrv.URL, "m", "p"); err == nil {
		t.Errorf("expected error on non-200")
	}

	// bad json
	badSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`not json`))
	}))
	defer badSrv.Close()
	if _, err := ollamaGenerate(badSrv.URL, "m", "p"); err == nil {
		t.Errorf("expected error on bad json")
	}

	// connection error (unreachable endpoint)
	if _, err := ollamaGenerate("http://127.0.0.1:0", "m", "p"); err == nil {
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
	if _, err := ollamaGenerate(truncSrv.URL, "m", "p"); err == nil {
		t.Errorf("expected error on truncated body")
	}
}
