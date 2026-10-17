package translator

import "github.com/alumigo/translator"

type TranslatorT[Error error] interface {
	ComposeTranslatorT[Error]
}

type Translator = translator.Translator
type Translators = []translator.Translator

type ComposeTranslatorT[Error error] interface {
	translator.TranslatorT[Error, any]
}
