package translator

import (
	"github.com/alumigo/translator"
	"golang.org/x/text/language"
)

type Error[E error] struct {
	translator.ComposeFromAny[E, any]
}

func NewError[E error]() *Error[E] {

	result := &Error[E]{}
	result.ComposeFromAny.Translator = result
	return result
}

func (this *Error[E]) Translate(e E, _ []language.Tag) (any, bool, error) {

	return e.Error(), true, nil

}
