package translator

import (
	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/errors"
	template3 "github.com/alumigo/errors/template"
	template2 "github.com/alumigo/template"
	"github.com/alumigo/translator"
	container2 "github.com/alumigo/translator/container"
	conversion2 "github.com/alumigo/translator/conversion"
	"golang.org/x/text/language"
)

type Type struct {
	*Language[*errors.Type]
	translator.ComposeFromAny[*errors.Type, any]
}

func NewType(
	Translator container.MapContainerT[language.Tag, conversion.Conversion[*errors.Type, any]],
) *Type {

	result := &Type{
		Language: NewLanguage[*errors.Type](Translator),
	}
	//result.ComposeForFrom.TranslatorFrom = result
	result.ComposeForFromTo.TranslatorFromTo = result
	result.ComposeFromAny.TranslatorFromTo = result
	//result.Language.ComposeTranslator.TranslatorT = result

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

	mapped, err := container2.NewMapLanguageFromTemplateKey[*errors.Type](
		tmpl,
		language.English,
		false,
		nil,
	)

	if err != nil {
		return nil, err
	}

	return NewType(mapped), nil
}
