package template

import (
	"text/template"

	template2 "github.com/alumigo/template"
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
