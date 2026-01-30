package handler

import (
	"fmt"

	"github.com/aeralia/errors/errors"
	"golang.org/x/text/language"
)

type Map struct {
	ComposeHandler[errors.Map]
}

func NewValidatorMap() *Map {

	result := &Map{}

	result.ComposeHandler = ComposeHandler[errors.Map]{
		HandlerT: result,
	}
	return result
}

func (this *Map) HandleT(errs errors.Map, lang language.Tag, Hs []Handler) (any, bool) {

	results := make(map[string]any, len(Hs))

	for key, err := range errs {

		if err == nil {
			continue
		}

		resH, ok := Handlers(Hs).Handle(err, lang, Hs)
		if ok {
			results[fmt.Sprint(key)] = resH
		} else {

			res, ok := Handlers(Hs).Handle(err, lang, Hs)
			if ok {
				results[fmt.Sprint(key)] = res
			} else {
				results[fmt.Sprint(key)] = err.Error()
			}
		}

	}

	return results, true

}
