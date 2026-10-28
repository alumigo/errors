package translator

import (
	"github.com/alumigo/conversion"
	"github.com/alumigo/errors"
	template3 "github.com/alumigo/errors/template"
	template2 "github.com/alumigo/template"
	"github.com/alumigo/translator"
	container2 "github.com/alumigo/translator/container"
	conversion2 "github.com/alumigo/translator/conversion"
	"golang.org/x/text/language"
)

type Value struct {
	*Language[*errors.Value]
	message translator.TranslatorAny
}

func NewValue(
	//Translator container.MapContainer[language.Tag, conversion.Conversion[*errors.Value, any]],
	Translator conversion.Conversion[[]language.Tag, conversion.Conversion[*errors.Value, any]],

	message translator.TranslatorAny,
) *Value {

	result := &Value{
		Language: NewLanguage[*errors.Value](Translator),
		message:  message,
	}
	result.ComposeFromAny.Translator = result

	return result

}

func NewValueDefault(
	message translator.TranslatorAny,
) (*Value, error) {

	valueEn, err := conversion2.NewValueEn()
	if err != nil {
		return nil, err
	}

	tmpl, err := template3.NewValue(nil, template2.CallbackFromConversion(valueEn.Convert))
	if err != nil {
		return nil, err
	}

	//mapped, err := container2.NewMapLanguageFromTemplateKey[*errors.Value](
	//	tmpl,
	//	language.English,
	//	false,
	//	nil,
	//)
	//
	//if err != nil {
	//	return nil, err
	//}

	mapped, err := template2.SplitLanguage(tmpl, false)
	if err != nil {
		return nil, err
	}
	template := container2.NewMapLanguageWithDefaultLanguage[template2.Template](mapped, language.English, nil)

	conversions := container2.NewMapLanguageWrapConversion[*errors.Value](template)

	return NewValue(conversions, message), nil
}

func (this *Value) Translate(e *errors.Value, lang []language.Tag) (any, bool, error) {

	result, ok, err := this.Language.Translate(e, lang)
	if !ok || err != nil {
		return nil, ok, err
	}

	if e.Previous != nil {

		result2, ok2, err2 := this.message.TranslateAny(e.Previous, lang)

		if !ok2 || err2 != nil {
			return nil, ok2, err2
		}

		return []any{result, result2}, true, nil
	}

	return result, ok, err
}
