package translator

import (
	"github.com/alumigo/errors"
	"github.com/alumigo/translator"

	"golang.org/x/text/language"
)

type Unwrapper[E errors.Unwrappable] struct {
	ComposeHandler[E]
	message translator.TranslatorT[errors.Errors, any]
}

func NewUnwrapper[E errors.Unwrappable](
	message translator.TranslatorT[errors.Errors, any],
) *Unwrapper[E] {

	result := &Unwrapper[E]{
		message: message,
	}
	result.ComposeHandler.TranslatorT = result
	return result
}

func (this *Unwrapper[E]) TranslateT(value E, lang language.Tag /*, subHandlers []Handler*/) (any, bool, error) {

	result, ok, err2 := this.message.Translate(value.Unwrap(), lang)
	if ok || err2 != nil {
		return result, ok, err2
	}

	return nil, false, nil

}
