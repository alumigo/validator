package template

import "embed"

const En string = "en.tpl"

//go:embed *.tpl
var Template embed.FS
