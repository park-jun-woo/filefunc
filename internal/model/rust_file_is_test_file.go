//ff:func feature=parse type=model control=sequence
//ff:what RustFile의 테스트 파일 여부를 반환하는 SourceFile 구현 메서드
package model

// IsTestFile returns whether the file is a test file (tests/ or benches/ path,
// or #[cfg(test)]/#[test] attribute present).
func (rf *RustFile) IsTestFile() bool { return rf.IsTest }
