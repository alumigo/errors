package message

import (
	"golang.org/x/text/language"
)

type Error[E error] struct {
	ComposeHandler[E]
}

func NewError[E error]() *Error[E] {

	result := &Error[E]{}
	result.ComposeHandler.MessageT = result
	return result
}

func (this *Error[E]) MessageT(errs E, _ language.Tag /*, _ []Message*/) (any, bool, error) {

	return errs.Error(), true, nil

}
