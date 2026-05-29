//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseRustTestFileCfg — #[cfg(test)] 모듈을 테스트 파일로 판정
package parse

import "testing"

func TestParseRustTestFileCfg(t *testing.T) {
	src := []byte(`#[cfg(test)]
mod tests {
	#[test]
	fn it_works() { assert_eq!(1, 1); }
}
`)
	r, err := parseRustSource("/proj/src/lib.rs", src)
	if err != nil {
		t.Fatalf("parseRustSource: %v", err)
	}
	if !r.IsTest {
		t.Error("IsTest = false, want true (#[cfg(test)])")
	}
}
