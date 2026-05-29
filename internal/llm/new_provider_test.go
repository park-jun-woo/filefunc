//ff:func feature=cli type=loader control=sequence
//ff:what test: TestNewProvider
package llm

import "testing"

func TestNewProvider(t *testing.T) {
	p, err := NewProvider("ollama", "http://localhost:11434", "llama3")
	if err != nil {
		t.Fatalf("ollama: unexpected error %v", err)
	}
	op, ok := p.(*OllamaProvider)
	if !ok {
		t.Fatalf("expected *OllamaProvider, got %T", p)
	}
	if op.Endpoint != "http://localhost:11434" || op.Model != "llama3" {
		t.Errorf("provider fields not set: %+v", op)
	}

	if _, err := NewProvider("bogus", "", ""); err == nil {
		t.Error("expected error for unsupported provider")
	}
}
