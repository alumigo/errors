package message

import (
	"github.com/alumigo/errors"
	"golang.org/x/text/language"
)

type Errors struct {
	ComposeHandler[errors.Errors]
	message Translate
}

func NewErrors(message Translate) *Errors {

	result := &Errors{
		message: message,
	}
	result.ComposeHandler.TranslateT = result

	return result
}

func (this *Errors) TranslateT(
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
