package message

import (
	"github.com/alumigo/container"
	conversion2 "github.com/alumigo/conversion"
	"github.com/alumigo/errors"
	template3 "github.com/alumigo/errors/template"
	"golang.org/x/text/language"
)

func NewType(
	translator container.MapContainerT[language.Tag, conversion2.Parameter[*errors.Type]],

) *Language[*errors.Type] {

	return NewLanguage[*errors.Type](translator)

}
func NewTypeDefault(
	typeCallback func(any) (string, error),
) (*Language[*errors.Type], error) {

	tmpl, err := template3.NewTypeLanguageMapped(nil, typeCallback, language.English, nil)
	if err != nil {
		return nil, err
	}

	return NewType(tmpl), nil

}
