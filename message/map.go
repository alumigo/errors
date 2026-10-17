package message

import (
	"fmt"

	"github.com/alumigo/errors"
	"golang.org/x/text/language"
)

type Map struct {
	ComposeHandler[errors.Map]
	message Translate
}

func NewMap(message Translate) *Map {

	result := &Map{
		message: message,
	}

	result.ComposeHandler.TranslateT = result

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
