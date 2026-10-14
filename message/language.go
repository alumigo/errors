package message

import (
	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	container2 "github.com/alumigo/i18n/container"
	template2 "github.com/alumigo/strings/template"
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
	result.ComposeHandler.MessageT = result
	return result
}

func NewLanguageSubTemplate[Type error](
	tmpl template2.Template,
	defaultLanguage language.Tag,
	includeParent bool,
	options []language.MatchOption,
) (*Language[Type], error) {

	mapped, err := container2.NewMapLanguageFromTemplateKey[Type](tmpl, defaultLanguage, includeParent, options)
	if err != nil {
		return nil, err
	}

	return NewLanguage[Type](mapped), nil

}

func (r *Language[Error]) MessageT(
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
