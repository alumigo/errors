package handler

import (
	"reflect"

	"github.com/aeralia/errors/errors"
	i18n_language "github.com/aeralia/i18n/language"
	"github.com/aeralia/i18n/translatable"
	"golang.org/x/text/language"
)

type Type struct {
	ComposeHandler[*errors.Type]
	translator *i18n_language.Map[translatable.TranslatableT[reflect.Type, any]]
}

func NewTypeDefault() (*Type, error) {

	template, err := translatable.NewTypeTemplateEn()
	if err != nil {
		return nil, err
	}

	tmap := i18n_language.NewMap[translatable.TranslatableT[reflect.Type, any]](
		map[language.Tag]translatable.TranslatableT[reflect.Type, any]{
			language.English: template,
		},
		template,
		nil,
	)

	result := NewType(tmap)
	return result, nil
}

func NewType(ref *i18n_language.Map[translatable.TranslatableT[reflect.Type, any]]) *Type {

	result := &Type{
		translator: ref,
	}
	result.ComposeHandler = ComposeHandler[*errors.Type]{
		HandlerT: result,
	}
	return result
}

func (r *Type) HandleT(err *errors.Type, lang language.Tag, subHandlers []Handler) (result any, ok bool) {

	r.translator.GetItemT(lang).TranslateT(err.Expected, err.Given)

	for _, handler := range subHandlers {

		result, ok = handler.Handle(err, lang, subHandlers)
		if ok {
			return
		}
	}

	return
}
