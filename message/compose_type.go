package message

import (
	"golang.org/x/text/language"
)

type ComposeHandler[Error error] struct {
	TranslateT[Error]
}

func (this ComposeHandler[Error]) Translate(
	err any,
	lang language.Tag,
) (any, bool, error) {

	asserted, ok := err.(Error)
	if ok {
		return this.TranslateT.TranslateT(asserted, lang)
	}

	return nil, false, nil
}
