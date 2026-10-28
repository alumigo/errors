package translator

import (
	"github.com/alumigo/translator"
	"golang.org/x/text/language"
)

type WrapErrorParam[F error, T any] struct {
	translator.Translator[F, T]
}

func NewWrapErrorParam[F error, T any](
	conversion translator.Translator[F, T],
) *WrapErrorParam[F, T] {

	return &WrapErrorParam[F, T]{
		Translator: conversion,
	}
}

func (r *WrapErrorParam[F, T]) Translate(e error, lang []language.Tag) (T, bool, error) {

	f, ok := e.(F)
	if ok {
		return r.Translator.Translate(f, lang)
	}

	var t T
	return t, false, nil

}
