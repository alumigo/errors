package template

import (
	"text/template"

	"github.com/alumigo/conversion"
	"github.com/alumigo/errors"
	container2 "github.com/alumigo/i18n/container"
	template2 "github.com/alumigo/strings/template"
	"golang.org/x/text/language"
)

func NewKey(
	tmpl template2.Template,
	valueCallback func(v any) (string, error),
) (template2.Template, error) {

	if tmpl == nil {
		tmpl = template2.NewText(template.New("key"))
	}

	tmpl.Funcs(template.FuncMap{
		"value": valueCallback,
	})

	return tmpl.Parse(Key)
}

func NewKeyLanguageMapped(
	tmpl template2.Template,
	valueCallback func(v any) (string, error),
	defaultLanguage language.Tag,
	options []language.MatchOption,
) (*container2.MapLanguageTemplate[conversion.Parameter[*errors.Key]], error) {

	var err error
	tmpl, err = NewKey(tmpl, valueCallback)
	if err != nil {
		return nil, err
	}

	return container2.NewMapLanguageFromTemplateKey[*errors.Key](tmpl, defaultLanguage, false, options)

}
