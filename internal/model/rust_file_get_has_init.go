//ff:func feature=parse type=model control=sequence
//ff:what RustFile의 init 함수 유무를 반환하는 SourceFile 구현 메서드 (Rust은 항상 false)
package model

// GetHasInit returns false — Rust has no Go-style init().
func (rf *RustFile) GetHasInit() bool { return false }
