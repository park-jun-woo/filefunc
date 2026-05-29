//ff:func feature=cli type=loader control=sequence
//ff:what test: TestCheckModel
package llm

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheckModel(t *testing.T) {
	// model exists → returns nil without prompting
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"models":[{"name":"have"}]}`))
	}))
	defer srv.Close()
	if err := CheckModel(srv.URL, "have"); err != nil {
		t.Errorf("model exists: unexpected error %v", err)
	}

	// unreachable endpoint → ModelExists false → reads stdin
	const ep = "http://127.0.0.1:0"

	// decline (default N) → error
	withStdin(t, "n\n", func() {
		if err := CheckModel(ep, "nope"); err == nil {
			t.Error("expected error when user declines")
		}
	})

	// EOF on stdin → read error
	withStdin(t, "", func() {
		if err := CheckModel(ep, "nope"); err == nil {
			t.Error("expected error on stdin EOF")
		}
	})

	// accept (y) → proceeds to PullModel against unreachable endpoint → error
	withStdin(t, "y\n", func() {
		if err := CheckModel(ep, "nope"); err == nil {
			t.Error("expected error from PullModel on unreachable endpoint")
		}
	})
}
