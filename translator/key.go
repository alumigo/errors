package translator

import (
	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/errors"
	template3 "github.com/alumigo/errors/template"
	container2 "github.com/alumigo/translator/container"
	conversion2 "github.com/alumigo/translator/conversion"
	"golang.org/x/text/language"
)

type Key struct {
	*Language[*errors.Key]
	message Translator
}

func NewKey(
	Translator container.MapContainerT[language.Tag, conversion.Parameter[*errors.Key]],
	message Translator,
) *Key {

	result := &Key{
		Language: NewLanguage[*errors.Key](Translator),
		message:  message,
	}
	result.Language.ComposeHandler.TranslatorT = result

	return result

}

func NewKeyDefault(message Translator) (*Key, error) {

	valueEn, err := conversion2.NewValueEn()
	if err != nil {
		return nil, err
	}

	tmpl, err := template3.NewKey(nil, valueEn.ConvertParamT)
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

func (r *Key) TranslateT(
	e *errors.Key,
	lang language.Tag,
) (any, bool, error) {

	result, ok, err := r.Language.TranslateT(e, lang)
	if !ok || err != nil {
		return nil, ok, err
	}

	if e.Previous != nil {

		result2, ok2, err2 := r.message.Translate(e.Previous, lang)

		if !ok2 || err2 != nil {
			return nil, ok2, err2
		}

		return []any{result, result2}, true, nil
	}

	return result, ok, err
}
