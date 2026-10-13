package message

//
//import (
//	"fmt"
//	"text/template"
//
//	"github.com/alumigo/errors"
//
//	"github.com/alumigo/container"
//
//	"github.com/alumigo/i18n/translatable"
//	"golang.org/x/text/language"
//)
//
//type Type struct {
//	ComposeHandler[*errors.Type]
//	Translator container.MapContainerT[language.Tag, translatable.TranslatableT[any]]
//}
//
//func NewTypeDefault() (*Type, error) {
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
//
//func NewType(
//	translator container.MapContainerT[language.Tag, translatable.TranslatableT[any]],
//) *Type {
//
//	result := &Type{
//		Translator: translator,
//	}
//	result.ComposeHandler = ComposeHandler[*errors.Type]{
//		HandlerT: result,
//	}
//	return result
//}
//
//func (r *Type) HandleT(err *errors.Type, lang language.Tag, subHandlers []Handler) (any, bool) {
//
//	t, tok, terr := r.Translator.GetItemT(lang)
//	if terr != nil {
//		// TODO FIX ERROR
//		fmt.Println(terr)
//		return nil, false
//	}
//	if !tok {
//		return nil, false
//	}
//
//	result, terr := t.TranslateT(err)
//	if terr != nil {
//		// TODO FIX ERROR
//		fmt.Println(terr)
//		return nil, false
//	}
//	return result, true
//}
