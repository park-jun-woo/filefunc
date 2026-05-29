//ff:type feature=cli type=model
//ff:what test: langStub — embeds GoFile but reports a configurable lang for dispatch coverage
package cli

import "github.com/park-jun-woo/filefunc/internal/model"

type langStub struct {
	*model.GoFile
	lang string
}
