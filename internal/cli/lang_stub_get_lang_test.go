//ff:func feature=cli type=util control=sequence
//ff:what test: langStub.GetLang — returns the configured lang string
package cli

func (s langStub) GetLang() string { return s.lang }
