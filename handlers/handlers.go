package handlers

import (
	"github.com/aeralia/errors/handler"
	"github.com/gookit/goutil/arrutil"
	"golang.org/x/text/language"
)

type Handlers []handler.Handler

func (this Handlers) Handle(err error, lang language.Tag, handlers []handler.Handler) (any, error) {

	if len(this) > 0 {
		handlers = append(arrutil.CloneSlice(handlers), this...)
	}

	for _, Handler := range this {

		result, subErr := Handler.Handle(err, lang, handlers)
		if subErr == nil {
			return result, nil
		}
	}

	return nil, err
}
