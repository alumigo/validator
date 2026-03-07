package template

import "embed"

//go:embed *.tpl
var Template embed.FS
