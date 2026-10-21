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

type Key struct {
	*Language[*errors.Key]
	message translator.TranslatorFromTo[error, any]
}

func NewKey(
	Translator container.MapContainerT[language.Tag, conversion.Conversion[*errors.Key, any]],
	message translator.TranslatorFromTo[error, any],
) *Key {

	result := &Key{
		Language: NewLanguage[*errors.Key](Translator),
		message:  message,
	}
	//result.Language.ComposeForFrom.TranslatorFrom = result
	result.Language.ComposeForFromTo.TranslatorFromTo = result

	return result

}

func NewKeyDefault(message translator.TranslatorFromTo[error, any]) (*Key, error) {

	valueEn, err := conversion2.NewValueEn()
	if err != nil {
		return nil, err
	}

	tmpl, err := template3.NewKey(nil, template2.CallbackFromConversion(valueEn.Convert))
	if err != nil {
		return nil, err
	}

	mapped, err := container2.NewMapLanguageFromTemplateKey[*errors.Key](
		tmpl,
		language.English,
		false,
		nil,
	)

	if err != nil {
		return nil, err
	}

	return NewKey(mapped, message), nil
}

func (r *Key) TranslateFromTo(
	e *errors.Key,
	lang language.Tag,
) (any, bool, error) {

	result, ok, err := r.Language.TranslateFromTo(e, lang)
	if !ok || err != nil {
		return nil, ok, err
	}

	if e.Previous != nil {

		result2, ok2, err2 := r.message.TranslateFromTo(e.Previous, lang)

		if !ok2 || err2 != nil {
			return nil, ok2, err2
		}

		return []any{result, result2}, true, nil
	}

	return result, ok, err
}
