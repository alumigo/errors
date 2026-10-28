package translator

import (
	"github.com/alumigo/errors"
	"github.com/alumigo/translator"
	"golang.org/x/text/language"
)

type Unwrapper[Error errors.Unwrappable] struct {
	translator.ComposeFromAny[Error, any]
	message translator.TranslatorAny
}

func NewUnwrapper[Error errors.Unwrappable](
	message translator.TranslatorAny,
) *Unwrapper[Error] {

	result := &Unwrapper[Error]{
		message: message,
	}
	result.ComposeFromAny.Translator = result

	return result
}

func (this *Unwrapper[Error]) Translate(value Error, lang []language.Tag) (any, bool, error) {

	result, ok, translateErr := this.message.TranslateAny(value.Unwrap(), lang)
	if ok || translateErr != nil {
		return result, ok, translateErr
	}

	return nil, false, nil

}
