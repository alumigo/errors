package template

import (
	template2 "text/template"
)

func NewType(
	tmpl *template2.Template,
	typeCallback func(v any) (string, error),
) (*template2.Template, error) {

	if tmpl == nil {
		tmpl = template2.New("type")
	}

	tmpl.Funcs(template2.FuncMap{
		"type": typeCallback,
	})

	return tmpl.Parse(Type)
}

//func NewTypeRender(tmpl *template2.Template, value any) (string, error) {
//
//	language.Amharic.String()
//	rt, ok := value.(reflect.Type)
//	if !ok {
//		rt = reflect.TypeOf(value)
//	}
//
//	key := "invalid"
//	if rt != nil {
//		key = rt.Kind().String()
//	}
//
//	buffer := &bytes.Buffer{}
//
//	err := tmpl.ExecuteTemplate(buffer, key, rt)
//	return buffer.String(), err
//}
