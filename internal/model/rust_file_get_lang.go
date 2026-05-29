//ff:func feature=parse type=model control=sequence
//ff:what RustFile의 언어("rust")를 반환하는 SourceFile 구현 메서드
package model

// GetLang returns "rust" for Rust source files.
func (rf *RustFile) GetLang() string { return "rust" }
