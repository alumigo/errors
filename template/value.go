package template

import (
	"text/template"

	template2 "github.com/alumigo/strings/template"
)

func NewValue(
	tmpl template2.Template,
	valueCallback func(v any) (string, error),
) (template2.Template, error) {

	if tmpl == nil {
		tmpl = template2.NewText(template.New("key"))
	}

	tmpl.Funcs(template.FuncMap{
		"value": valueCallback,
	})

	return tmpl.Parse(Value)
}

//
//func NewValueLanguageMapped(
//	tmpl template2.Template,
//	valueCallback func(v any) (string, error),
//	defaultLanguage language.Tag,
//	options []language.MatchOption,
//) (*container2.MapLanguageTemplate[conversion.Parameter[*errors.Value]], error) {
//
//	var err error
//	tmpl, err = NewValue(tmpl, valueCallback)
//	if err != nil {
//		return nil, err
//	}
//
//	return container2.NewMapLanguageFromTemplateKey[*errors.Value](tmpl, defaultLanguage, false, options)
//
//}
