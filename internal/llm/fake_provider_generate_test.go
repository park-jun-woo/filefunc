//ff:func feature=cli type=model control=sequence
//ff:what test: fakeProvider.Generate — returns the canned response and error
package llm

func (f fakeProvider) Generate(prompt string) (string, error) {
	return f.response, f.err
}
