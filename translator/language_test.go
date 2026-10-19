package translator

import (
	"testing"

	"github.com/alumigo/translator"
)

func TestLanguageCompatibility(t *testing.T) {

	var _ translator.Translator = NewLanguage[error](nil)
	var _ translator.TranslatorFrom[error] = NewLanguage[error](nil)
	var _ translator.TranslatorFromTo[error, any] = NewLanguage[error](nil)
}
