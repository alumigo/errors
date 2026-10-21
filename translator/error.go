package translator

import (
	"fmt"

	"github.com/alumigo/translator"
	"golang.org/x/text/language"
)

type Error[E error] struct {
	translator.ComposeForFromTo[error, E, any]
	//translator.ComposeForFrom[error]
}

func NewError[E error]() *Error[E] {

	result := &Error[E]{}
	//result.ComposeForFrom.TranslatorFrom = result
	result.ComposeForFromTo.TranslatorFromTo = result
	return result
}

func (this *Error[E]) TranslateFromTo(errs E, _ language.Tag) (any, bool, error) {

	return fmt.Sprintf("%T: %s", errs, errs.Error()), true, nil

}
