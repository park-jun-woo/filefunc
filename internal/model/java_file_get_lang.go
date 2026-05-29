//ff:func feature=parse type=model control=sequence
//ff:what JavaFile의 언어("java")를 반환하는 SourceFile 구현 메서드
package model

// GetLang returns "java" for Java source files.
func (jf *JavaFile) GetLang() string { return "java" }
