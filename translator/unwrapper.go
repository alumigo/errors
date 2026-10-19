package translator

import (
	"github.com/alumigo/errors"
	"github.com/alumigo/translator"
	"golang.org/x/text/language"
)

type Unwrapper[E errors.Unwrappable] struct {
	translator.ComposeForFrom[error]
	translator.ComposeForFromTo[error, E, any]
	message translator.TranslatorFrom[error]
}

func NewUnwrapper[E errors.Unwrappable](
	message translator.TranslatorFrom[error],
) *Unwrapper[E] {

	result := &Unwrapper[E]{
		message: message,
	}
	result.ComposeForFrom.TranslatorFrom = result
	result.ComposeForFromTo.TranslatorFromTo = result

	return result
}

func (this *Unwrapper[E]) TranslateFromTo(value E, lang language.Tag) (any, bool, error) {

	result, ok, err2 := this.message.TranslateFrom(value.Unwrap(), lang)
	if ok || err2 != nil {
		return result, ok, err2
	}

	return nil, false, nil

}
