package message

import (
	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/errors"
	template3 "github.com/alumigo/errors/template"
	container2 "github.com/alumigo/i18n/container"
	conversion2 "github.com/alumigo/i18n/conversion"
	"golang.org/x/text/language"
)

type Type struct {
	*Language[*errors.Type]
}

func NewType(
	Translator container.MapContainerT[language.Tag, conversion.Parameter[*errors.Type]],
) *Type {

	result := &Type{
		Language: NewLanguage[*errors.Type](Translator),
	}
	result.Language.ComposeHandler.MessageT = result

	return result

}

func NewTypeDefault() (*Type, error) {

	typeEn, err := conversion2.NewTypeEn()
	if err != nil {
		return nil, err
	}

	tmpl, err := template3.NewType(nil, typeEn.ConvertParamT)
	if err != nil {
		return nil, err
	}

	mapped, err := container2.NewMapLanguageFromTemplateKey[*errors.Type](
		tmpl,
		language.English,
		false,
		nil,
	)

	if err != nil {
		return nil, err
	}

	//tmpl, err := template3.NewTypeLanguageMapped(nil, valueCallback, language.English, nil)
	//if err != nil {
	//	return nil, err
	//}

	return NewType(mapped), nil
}
