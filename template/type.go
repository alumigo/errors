package template

import (
	"text/template"

	"github.com/alumigo/conversion"
	"github.com/alumigo/errors"
	container2 "github.com/alumigo/i18n/container"
	template2 "github.com/alumigo/strings/template"
	"golang.org/x/text/language"
)

func NewType(
	tmpl template2.Template,
	typeCallback func(v any) (string, error),
) (template2.Template, error) {

	if tmpl == nil {
		tmpl = template2.NewText(template.New("type"))
	}

	tmpl.Funcs(template.FuncMap{
		"type": typeCallback,
	})

	return tmpl.Parse(Type)
}

func NewTypeLanguageMapped(
	tmpl template2.Template,
	typeCallback func(v any) (string, error),
	defaultLanguage language.Tag,
	options []language.MatchOption,
) (*container2.MapLanguageTemplate[conversion.Parameter[*errors.Type]], error) {

	var err error
	tmpl, err = NewType(tmpl, typeCallback)
	if err != nil {
		return nil, err
	}

	return container2.NewMapLanguageFromTemplateKey[*errors.Type](tmpl, defaultLanguage, false, options)

}
