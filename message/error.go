package message

import (
	"fmt"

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

func (this *Error[E]) MessageT(errs E, _ language.Tag) (any, bool, error) {

	return fmt.Sprintf("%T: %s", errs, errs.Error()), true, nil

}
