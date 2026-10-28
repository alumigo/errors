package translator

import (
	"fmt"

	"github.com/alumigo/translator"
	"golang.org/x/text/language"
)

type Error[E error] struct {
	translator.ComposeFromAny[E, any]
	//translator.ComposeForFrom[error]
}

func NewError[E error]() *Error[E] {

	result := &Error[E]{}
	//result.ComposeForFrom.TranslatorFrom = result
	result.ComposeFromAny.Translator = result
	return result
}

func (this *Error[E]) Translate(errs E, _ []language.Tag) (any, bool, error) {

	return fmt.Sprintf("%T: %s", errs, errs.Error()), true, nil

}
