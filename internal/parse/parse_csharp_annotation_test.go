//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseCSharpAnnotation
package parse

import "testing"

func TestParseCSharpAnnotation(t *testing.T) {
	ann, err := ParseCSharpAnnotation("testdata/cs_annotated.cs")
	if err != nil {
		t.Fatalf("ParseCSharpAnnotation failed: %v", err)
	}
	if ann == nil {
		t.Fatal("annotation is nil")
	}
	if ann.Func["feature"] != "validate" {
		t.Errorf("feature = %q, want %q", ann.Func["feature"], "validate")
	}
	if ann.Func["control"] != "sequence" {
		t.Errorf("control = %q, want %q", ann.Func["control"], "sequence")
	}
	if ann.What != "C# 유효성 검증 함수" {
		t.Errorf("What = %q, want %q", ann.What, "C# 유효성 검증 함수")
	}
	if ann.Why != "타입 안전성 확보" {
		t.Errorf("Why = %q, want %q", ann.Why, "타입 안전성 확보")
	}

	none, err := ParseCSharpAnnotation("testdata/calculator.cs")
	if err != nil {
		t.Fatalf("ParseCSharpAnnotation(calculator) failed: %v", err)
	}
	if none != nil {
		t.Errorf("expected nil annotation for unannotated file, got %v", none)
	}

	if _, err := ParseCSharpAnnotation("testdata/does_not_exist.cs"); err == nil {
		t.Error("expected error for missing file, got nil")
	}

	if _, err := ParseCSharpAnnotation("testdata/cs_toolong.cs"); err == nil {
		t.Error("expected scanner error for over-long line, got nil")
	}
}
