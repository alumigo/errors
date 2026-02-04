package tpl

import "embed"

type TemplateType string

const TemplateTypeEn TemplateType = "type_en.tpl"

//go:embed *.tpl
var Template embed.FS
