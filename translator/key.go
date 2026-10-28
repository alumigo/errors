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

type Key struct {
	*Language[*errors.Key]
	message translator.TranslatorAny
}

func NewKey(
	//Translator container.MapContainer[[]language.Tag, conversion.Conversion[*errors.Key, any]],
	Translator conversion.Conversion[[]language.Tag, conversion.Conversion[*errors.Key, any]],
	message translator.TranslatorAny,
) *Key {

	result := &Key{
		Language: NewLanguage[*errors.Key](Translator),
		message:  message,
	}
	//result.Language.ComposeForFrom.TranslatorFrom = result
	result.Language.ComposeFromAny.Translator = result

	return result

}

func NewKeyDefault(message translator.TranslatorAny) (*Key, error) {

	valueEn, err := conversion2.NewValueEn()
	if err != nil {
		return nil, err
	}

	tmpl, err := template3.NewKey(nil, template2.CallbackFromConversion(valueEn.Convert))
	if err != nil {
		return nil, err
	}

	mapped, err := template2.SplitLanguage(tmpl, false)
	if err != nil {
		return nil, err
	}

	template := container2.NewMapLanguageWithDefaultLanguage[template2.Template](mapped, language.English, nil)

	conversions := container2.NewMapLanguageWrapConversion[*errors.Key](template)

	return NewKey(conversions, message), nil

	//mapped, err := container2.NewMapLanguageFromTemplateKey[*errors.Key](
	//	tmpl,
	//	language.English,
	//	false,
	//	nil,
	//)
	//
	//if err != nil {
	//	return nil, err
	//}
	//
	//return NewKey(mapped, message), nil
}

func (r *Key) Translate(
	e *errors.Key,
	lang []language.Tag,
) (any, bool, error) {

	result, ok, err := r.Language.Translate(e, lang)
	if !ok || err != nil {
		return nil, ok, err
	}

	if e.Previous != nil {

		result2, ok2, err2 := r.message.TranslateAny(e.Previous, lang)

		if !ok2 || err2 != nil {
			return nil, ok2, err2
		}

		return []any{result, result2}, true, nil
	}

	return result, ok, err
}
