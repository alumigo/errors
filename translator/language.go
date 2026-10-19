package translator

import (
	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/translator"
	"golang.org/x/text/language"
)

type Language[Error error] struct {
	translator.ComposeForFrom[error]
	translator.ComposeForFromTo[error, Error, any]
	container.MapContainerT[language.Tag, conversion.Parameter[Error]]
}

func NewLanguage[Error error](
	translator container.MapContainerT[language.Tag, conversion.Parameter[Error]],
) *Language[Error] {

	result := &Language[Error]{
		MapContainerT: translator,
	}
	result.ComposeForFrom.TranslatorFrom = result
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

	result, err2 := t.ConvertParam(e)
	return result, err2 == nil, err2
}
