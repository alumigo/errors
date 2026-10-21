package translator

import (
	"testing"

	"github.com/alumigo/translator"
)

func TestLanguageCompatibility(t *testing.T) {

	var _ translator.TranslatorAny = NewLanguage[error](nil)
	var _ translator.Translator[error, any] = NewLanguage[error](nil)
}
