//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseRustSource — func/method 분류, type/var 추출, body hash 검증
package parse

import "testing"

func TestParseRustSource(t *testing.T) {
	src := []byte(`use std::fmt;
const MAX: i32 = 10;
static NAME: &str = "x";

struct Point { x: i32 }
enum Color { Red, Green }
trait Shape { fn area(&self) -> f64; }
union U { a: i32 }
type Alias = i32;

fn free_func(a: i32) -> i32 {
	helper(a)
}

impl Point {
	fn dist(&self) -> i32 {
		self.x
	}
}
`)
	r, err := parseRustSource("/proj/src/lib.rs", src)
	if err != nil {
		t.Fatalf("parseRustSource: %v", err)
	}
	if len(r.Funcs) != 1 || r.Funcs[0] != "free_func" {
		t.Errorf("Funcs = %v, want [free_func]", r.Funcs)
	}
	if len(r.Methods) != 1 || r.Methods[0] != "dist" {
		t.Errorf("Methods = %v, want [dist]", r.Methods)
	}
	if len(r.Types) != 5 {
		t.Errorf("Types = %v, want 5 (struct/enum/trait/union/alias)", r.Types)
	}
	if len(r.Vars) != 2 {
		t.Errorf("Vars = %v, want 2 (const + static)", r.Vars)
	}
	if r.BodyHash == "" {
		t.Error("BodyHash empty, want hash of first function_item")
	}
	if r.IsTest {
		t.Error("IsTest = true, want false")
	}

	empty, err := parseRustSource("/proj/src/empty.rs", []byte("const ONLY: i32 = 1;\n"))
	if err != nil {
		t.Fatalf("parseRustSource empty: %v", err)
	}
	if empty.BodyHash != "" {
		t.Errorf("BodyHash = %q, want empty when no function_item", empty.BodyHash)
	}
}
