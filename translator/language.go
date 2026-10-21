package translator

import (
	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/translator"
	"golang.org/x/text/language"
)

type Language[Error error] struct {
	container.MapContainer[language.Tag, conversion.Conversion[Error, any]]
	translator.ComposeFromAny[Error, any]
}

func NewLanguage[Error error](
	translator container.MapContainer[language.Tag, conversion.Conversion[Error, any]],
) *Language[Error] {

	result := &Language[Error]{
		MapContainer: translator,
	}
	result.ComposeFromAny.Translator = result
	return result
}

func (this *Language[Error]) Translate(e Error, lang language.Tag) (any, bool, error) {

	t, ok, err := this.MapContainer.GetItem(lang)
	if !ok || err != nil {
		return nil, ok, err
	}

	result, ok2, err2 := t.Convert(e)
	return result, ok2, err2
}
