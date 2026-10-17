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

type Key struct {
	*Language[*errors.Key]
	message Message
}

func NewKey(
	Translator container.MapContainerT[language.Tag, conversion.Parameter[*errors.Key]],
	message Message,
) *Key {

	result := &Key{
		Language: NewLanguage[*errors.Key](Translator),
		message:  message,
	}
	result.Language.ComposeHandler.MessageT = result

	return result

}

func NewKeyDefault(
	message Message,
) (*Key, error) {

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

	//tmpl, err := template3.NewKeyLanguageMapped(nil, valueCallback, language.English, nil)
	//if err != nil {
	//	return nil, err
	//}

	return NewKey(mapped, message), nil
}

func (r *Key) MessageT(
	e *errors.Key,
	lang language.Tag,
) (any, bool, error) {

	result, ok, err := r.Language.MessageT(e, lang)
	if !ok || err != nil {
		return nil, ok, err
	}

	if e.Previous != nil {

		result2, ok2, err2 := r.message.Message(e.Previous, lang)

		if !ok2 || err2 != nil {
			return nil, ok2, err2
		}

		return []any{result, result2}, true, nil
	}

	return result, ok, err
}
