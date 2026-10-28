package translator

import (
	"github.com/alumigo/conversion"
	"github.com/alumigo/translator"
	"golang.org/x/text/language"
)

type Language[Error error] struct {
	conversion conversion.Conversion[[]language.Tag, conversion.Conversion[Error, any]]
	translator.ComposeFromAny[Error, any]
}

func NewLanguage[Error error](
	translator conversion.Conversion[[]language.Tag, conversion.Conversion[Error, any]],
) *Language[Error] {

	result := &Language[Error]{
		conversion: translator,
	}
	result.ComposeFromAny.Translator = result
	return result
}

func (this *Language[Error]) Translate(e Error, lang []language.Tag) (any, bool, error) {

	conv, ok, err := this.conversion.Convert(lang)
	if !ok || err != nil {
		return nil, ok, err
	}

	var result any
	result, ok, err = conv.Convert(e)
	return result, ok, err
}
