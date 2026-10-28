package translator

import (
	"github.com/alumigo/conversion"
	"github.com/alumigo/errors"
	template3 "github.com/alumigo/errors/template"
	template2 "github.com/alumigo/template"
	container2 "github.com/alumigo/translator/container"
	conversion2 "github.com/alumigo/translator/conversion"
	"golang.org/x/text/language"
)

type Type struct {
	*Language[*errors.Type]
	//translator.ComposeFromAny[*errors.Type, any]
}

func NewType(
	//Translator container.MapContainer[language.Tag, conversion.Conversion[*errors.Type, any]],
	Translator conversion.Conversion[[]language.Tag, conversion.Conversion[*errors.Type, any]],
) *Type {

	result := &Type{
		Language: NewLanguage[*errors.Type](Translator),
	}
	result.ComposeFromAny.Translator = result

	return result

}

func NewTypeDefault() (*Type, error) {

	typeEn, err := conversion2.NewTypeEn()
	if err != nil {
		return nil, err
	}

	tmpl, err := template3.NewType(nil, template2.CallbackFromConversion(typeEn.Convert))
	if err != nil {
		return nil, err
	}

	mapped, err := template2.SplitLanguage(tmpl, false)
	if err != nil {
		return nil, err
	}

	//mapped, err := container2.NewMapLanguageFromTemplateKey[*errors.Type](
	//	tmpl,
	//	language.English,
	//	false,
	//	nil,
	//)
	//
	//if err != nil {
	//	return nil, err
	//}

	template := container2.NewMapLanguageWithDefaultLanguage[template2.Template](mapped, language.English, nil)

	conversions := container2.NewMapLanguageWrapConversion[*errors.Type](template)

	return NewType(conversions), nil
}
