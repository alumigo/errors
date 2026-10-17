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

type Value struct {
	*Language[*errors.Value]
	message Message
}

func NewValue(
	Translator container.MapContainerT[language.Tag, conversion.Parameter[*errors.Value]],
	message Message,
) *Value {

	result := &Value{
		Language: NewLanguage[*errors.Value](Translator),
		message:  message,
	}
	result.Language.ComposeHandler.MessageT = result

	return result

}

func NewValueDefault(
	//valueCallback func(v any) (string, error),
	message Message,
) (*Value, error) {

	valueEn, err := conversion2.NewValueEn()
	if err != nil {
		return nil, err
	}

	tmpl, err := template3.NewValue(nil, valueEn.ConvertParamT)
	if err != nil {
		return nil, err
	}

	mapped, err := container2.NewMapLanguageFromTemplateKey[*errors.Value](
		tmpl,
		language.English,
		false,
		nil,
	)

	if err != nil {
		return nil, err
	}

	//tmpl, err := template3.NewValueLanguageMapped(nil, valueCallback, language.English, nil)
	//if err != nil {
	//	return nil, err
	//}

	return NewValue(mapped, message), nil
}

func (r *Value) MessageT(
	e *errors.Value,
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
