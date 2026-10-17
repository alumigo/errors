package translator

import (
	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"golang.org/x/text/language"
)

type Language[Error error] struct {
	ComposeHandler[Error]
	container.MapContainerT[language.Tag, conversion.Parameter[Error]]
}

func NewLanguage[Error error](
	translator container.MapContainerT[language.Tag, conversion.Parameter[Error]],
) *Language[Error] {

	result := &Language[Error]{
		MapContainerT: translator,
	}
	result.ComposeHandler.TranslatorT = result
	return result
}

func (r *Language[Error]) TranslateT(
	e Error,
	lang language.Tag,
) (any, bool, error) {

	translator, ok, err := r.MapContainerT.GetItemT(lang)
	if !ok || err != nil {
		return nil, ok, err
	}

	result, err2 := translator.ConvertParam(e)
	return result, err2 == nil, err2
}
