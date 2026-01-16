package handler

import (
	"golang.org/x/text/language"
)

type Handlers []Handler

func (this Handlers) Handle(err error, lang language.Tag, subHandlers []Handler) (any, bool) {

	handlers := MergeHandlers(this, subHandlers)

	for _, Handler := range this {

		result, subErr := Handler.Handle(err, lang, handlers)
		if subErr {
			return result, true
		}
	}

	return nil, false
}

func HandlersExclude[Exclude comparable](
	exclude Exclude,
	Handlers []Handler,
	err error,
	lang language.Tag,
) (any, bool) {

	//result := make([]handler.Handler, 0, len(Handlers))
	var result any
	for _, H := range Handlers {

		asserted, ok := H.(Exclude)
		if ok {
			if asserted == exclude {
				continue
			}
		}

		result, ok = H.Handle(err, lang, Handlers)
		if ok {
			return result, true
		}
	}

	return nil, false
}
