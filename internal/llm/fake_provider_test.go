//ff:type feature=cli type=model
//ff:what test: fakeProvider — a stub Provider returning a canned response/error
package llm

type fakeProvider struct {
	response string
	err      error
}
