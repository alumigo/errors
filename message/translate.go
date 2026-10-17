package message

import "github.com/alumigo/translator"

type TranslateT[Error error] interface {
	ComposeTranslateT[Error]
}

type Translate = translator.Translator

type ComposeTranslateT[Error error] interface {
	translator.TranslatorT[Error, any]
}
