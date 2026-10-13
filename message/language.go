package message

import (
	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"golang.org/x/text/language"
)

type Language[Error error] struct {
	ComposeHandler[Error]
	Translator container.MapContainerT[language.Tag, conversion.Parameter[Error]]
}

//
//func NewTypeDefault() (*Language, error) {
//
//	t, err := translatable.NewTypeTemplateEn()
//	if err != nil {
//		return nil, err
//	}
//	tmpl := template.New("")
//	tmpl.Funcs(template.FuncMap{
//		"type": t.Translate,
//	})
//	//_, err = tmpl.ParseFS(tpl.Template, string(tpl.TemplateTypeEn))
//	//if err != nil {
//	//	return nil, err
//	//}
//	en := translatable.NewTemplate[any](tmpl.Lookup(language.English.String()))
//
//	templateMap := translatable.NewMap[translatable.TranslatableT[any]](
//		map[language.Tag]translatable.TranslatableT[any]{
//			language.English: en,
//		},
//		en,
//		nil,
//	)
//
//	result := NewType(templateMap)
//	return result, nil
//}

func NewLanguage[Error error](
	translator container.MapContainerT[language.Tag, conversion.Parameter[Error]],
) *Language[Error] {

	result := &Language[Error]{
		Translator: translator,
	}
	result.ComposeHandler.HandlerT = result
	return result
}

func (r *Language[Error]) HandleT(
	e Error,
	lang language.Tag,
	subHandlers []Handler,
) (any, bool, error) {

	translator, ok, err := r.Translator.GetItemT(lang)
	if !ok || err != nil {
		return nil, ok, err
	}

	result, err2 := translator.ConvertParam(e)
	return result, err2 == nil, err2
}
