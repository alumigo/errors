package message

import "golang.org/x/text/language"

type ComposeHandler[Error error] struct {
	MessageT[Error]
}

func (this *ComposeHandler[Error]) Message(
	err error,
	lang language.Tag,
	// handlers []Message,
) (result any, _ bool, _ error) {

	asserted, ok := err.(Error)
	if ok {
		return this.MessageT.MessageT(asserted, lang /*, handlers*/)
	}

	return
}
