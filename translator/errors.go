package translator

import (
	"github.com/alumigo/errors"
	"github.com/alumigo/translator"
	"golang.org/x/text/language"
)

type Errors struct {
	//translator.ComposeForFrom[error]
	translator.ComposeFromAny[errors.Errors, any]

	//translator.ComposeForFromTo[error, errors.Errors, any]
	message translator.Translator
}

func NewErrors(message translator.Translator) *Errors {

	result := &Errors{
		message: message,
	}
	//result.ComposeForFrom.TranslatorFrom = result
	result.ComposeFromAny.TranslatorFromTo = result

	return result
}

func (this *Errors) TranslateFromTo(
	errors errors.Errors,
	lang language.Tag,
) (any, bool, error) {

	results := make([]any, 0, len(errors))

	for _, err := range errors {

		if err == nil {
			continue
		}

		res, ok, err2 := this.message.Translate(err, lang)
		if !ok || err2 != nil {
			return nil, ok, err2
		}
		results = append(results, res)

	}

	if len(results) == 0 {
		return nil, true, nil
	}

	return results, true, nil
}
