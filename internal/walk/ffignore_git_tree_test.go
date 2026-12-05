//ff:func feature=parse type=util control=sequence
//ff:what test helper: git 대조 시험에 쓰는 파일 트리 (루트 기준 상대 경로)
package walk

func ffignoreGitTree() []string {
	return []string{
		"a.go", "a.log", "b.txt", "ab.txt", "c.go", "A.GO", "test.go",
		"#hash.go", "!bang.go", "a b.go", "end", "end ", "x*y.go",
		"foo/x.go", "foo/bar/y.go", "barfoo/x.go", "bar/foo",
		"src/a.log", "src/b.go", "src/foo/z.go", "src/vendor/n.go",
		"vendor/m.go", "docs/readme.md", "docs/sub/deep/c.go",
		"build/out.go", "x/build/out.go", "lib/test.go",
		"a/b.go", "a/b/c/d.go", "abc/x.go", "deep/a/b/foo/q.go",
		"keep/me.go", "keep/drop.go", "Gen/api.go", "gen/api.go",
		"7.go", "한글/파일.go",
	}
}
