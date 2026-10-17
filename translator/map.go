package translator

import (
	"fmt"

	"github.com/alumigo/errors"
	"golang.org/x/text/language"
)

type Map struct {
	ComposeHandler[errors.Map]
	message Translator
}

func NewMap(message Translator) *Map {

	result := &Map{
		message: message,
	}

	result.ComposeHandler.TranslatorT = result

	return result
}

func (this *Map) TranslateT(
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
