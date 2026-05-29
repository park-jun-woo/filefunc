//ff:func feature=validate type=util control=selection
//ff:what 현재 언어에 대해 타 언어 확장자 목록 반환
package cli

// foreignExtensions returns the file extensions that are foreign to the given language.
func foreignExtensions(lang string) []string {
	switch lang {
	case "go":
		return []string{".py", ".ts", ".tsx", ".cs", ".java", ".rs"}
	case "python":
		return []string{".go", ".ts", ".tsx", ".cs", ".java", ".rs"}
	case "typescript":
		return []string{".go", ".py", ".cs", ".java", ".rs"}
	case "csharp":
		return []string{".go", ".py", ".ts", ".tsx", ".java", ".rs"}
	case "java":
		return []string{".go", ".py", ".ts", ".tsx", ".cs", ".rs"}
	case "rust":
		return []string{".go", ".py", ".ts", ".tsx", ".cs", ".java"}
	default:
		return nil
	}
}
