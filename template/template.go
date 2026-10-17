package template

import _ "embed"

//go:embed type.tpl
var Type string

//go:embed key.tpl
var Key string

//go:embed value.tpl
var Value string
