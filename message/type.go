package message

import (
	"github.com/alumigo/errors"
	template3 "github.com/alumigo/errors/template"
	"github.com/alumigo/i18n/conversion"
	"golang.org/x/text/language"
)

func NewType(
	typeCallback func(any) (string, error),
) (*Language[*errors.Type], error) {

	tmpl, err := template3.NewType(nil, typeCallback)
	if err != nil {
		return nil, err
	}

	return NewLanguageSubTemplate[*errors.Type](tmpl, language.English, false, nil)

}

func NewTypeDefault() (*Language[*errors.Type], error) {

	instances, err := conversion.NewTypeEn()
	if err != nil {
		return nil, err
	}

	tmpl, err2 := NewType(instances.ConvertParamT)
	if err2 != nil {
		return nil, err2
	}

	return tmpl, nil
}
