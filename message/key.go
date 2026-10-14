package message

import (
	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/errors"
	template3 "github.com/alumigo/errors/template"
	"golang.org/x/text/language"
)

type Key struct {
	Translator container.MapContainerT[language.Tag, conversion.Parameter[*errors.Key]]
	message    Message
	ComposeHandler[*errors.Key]
}

func NewKey(
	Translator container.MapContainerT[language.Tag, conversion.Parameter[*errors.Key]],
	message Message,
) *Key {

	result := &Key{
		Translator: Translator,
		message:    message,
	}
	result.ComposeHandler.MessageT = result

	return result

}

func NewKeyDefault(
	valueCallback func(v any) (string, error),
	message Message,
) (*Key, error) {

	tmpl, err := template3.NewKeyLanguageMapped(nil, valueCallback, language.English, nil)
	if err != nil {
		return nil, err
	}

	return NewKey(tmpl, message), nil

}

func (r *Key) MessageT(
	e *errors.Key,
	lang language.Tag,
) (any, bool, error) {

	translator, ok, err := r.Translator.GetItemT(lang)
	if !ok || err != nil {
		return nil, ok, err
	}

	result, err2 := translator.ConvertParam(e)

	if e.Previous != nil {
		result2, ok2, err3 := r.message.Message(e.Previous, lang)
		if !ok2 || err3 != nil {
			return nil, ok2, err3
		}

		return []any{result, result2}, true, nil
	}

	return result, err2 == nil, err2
}
