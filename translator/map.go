package translator

import (
	"fmt"

	"github.com/alumigo/errors"
	"github.com/alumigo/translator"
	"golang.org/x/text/language"
)

type Map struct {
	translator.ComposeFromAny[errors.Map, any]
	//translator.ComposeForFromTo[]
	//translator.ComposeForFrom[error]
	//translator.ComposeForFromTo[error, errors.Map, any]
	message translator.Translator
}

func NewMap(message translator.Translator) *Map {

	result := &Map{
		message: message,
	}

	//result.ComposeForFrom.TranslatorFrom = result
	result.ComposeFromAny.TranslatorFromTo = result

	return result
}

func (this *Map) TranslateFromTo(
	value errors.Map,
	lang language.Tag,
) (any, bool, error) {

	results := make(map[string]any, len(value))

	for key, err := range value {

		if err == nil {
			continue
		}

		subResult, ok, err2 := this.message.Translate(err, lang /*, handlers*/)
		if !ok || err2 != nil {
			return nil, ok, err2
		}

		results[fmt.Sprint(key)] = subResult

	}

	if len(results) == 0 {
		return nil, true, nil
	}

	return results, true, nil

}
