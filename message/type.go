package message

import (
	"github.com/alumigo/conversion"
	"github.com/alumigo/errors"
	template3 "github.com/alumigo/errors/template"
	conversion2 "github.com/alumigo/i18n/conversion"
	language2 "github.com/alumigo/i18n/language"
	"golang.org/x/text/language"
)

func NewType(
	typeCallback func(any) (string, error),
) (*Language[*errors.Type], error) {

	tmpl, err := template3.NewType(nil, typeCallback)
	if err != nil {
		return nil, err
	}

	var defaults conversion.Parameter[*errors.Type]
	maps := make(map[language.Tag]conversion.Parameter[*errors.Type])
	for _, v := range tmpl.Templates() {

		subName := v.Name()
		if subName == tmpl.Name() {
			continue
		}

		tag, err2 := language.Parse(subName)
		if err2 != nil {
			return nil, err2
		}

		result := conversion2.NewTemplate[*errors.Type](v)
		maps[tag] = result
		if tag == language.English {
			defaults = result
		}
	}

	return NewLanguage[*errors.Type](language2.NewMap(maps, language2.MapOptionDefault(defaults))), nil

}
