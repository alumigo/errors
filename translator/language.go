package translator

import (
	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/translator"
	"golang.org/x/text/language"
)

type Language[Error error] struct {
	//translator.ComposeForFrom[error]
	translator.ComposeForFromTo[error, Error, any]
	container.MapContainerT[language.Tag, conversion.Conversion[Error, any]]
}

func NewLanguage[Error error](
	translator container.MapContainerT[language.Tag, conversion.Conversion[Error, any]],
) *Language[Error] {

	result := &Language[Error]{
		MapContainerT: translator,
	}
	//result.ComposeForFrom.TranslatorFrom = result
	result.ComposeForFromTo.TranslatorFromTo = result
	return result
}

func (r *Language[Error]) TranslateFromTo(
	e Error,
	lang language.Tag,
) (any, bool, error) {

	t, ok, err := r.MapContainerT.GetItemT(lang)
	if !ok || err != nil {
		return nil, ok, err
	}

	result, ok2, err2 := t.Convert(e)
	return result, ok2, err2
}
