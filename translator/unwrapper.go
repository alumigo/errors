package translator

import (
	"github.com/alumigo/errors"
	"github.com/alumigo/translator"
	"golang.org/x/text/language"
)

type Unwrapper[E errors.Unwrappable] struct {
	//translator.ComposeForFrom[error]
	//translator.ComposeForFromTo[error, E, any]
	translator.ComposeFromAny[E, any]
	message translator.TranslatorAny
}

func NewUnwrapper[E errors.Unwrappable](
	message translator.TranslatorAny,
) *Unwrapper[E] {

	result := &Unwrapper[E]{
		message: message,
	}
	//result.ComposeForFrom.TranslatorFrom = result
	//result.ComposeForFromTo.TranslatorFromTo = result
	result.ComposeFromAny.Translator = result

	return result
}

func (this *Unwrapper[E]) Translate(value E, lang language.Tag) (any, bool, error) {

	result, ok, err2 := this.message.TranslateAny(value.Unwrap(), lang)
	if ok || err2 != nil {
		return result, ok, err2
	}

	return nil, false, nil

}
