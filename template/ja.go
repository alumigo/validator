package template

import (
	_ "embed"
	"strings"
	"text/template"

	template2 "github.com/alumigo/strings/template"
)

func NewJa(
	tmpl template2.Template,
	Type func(any) (string, error),
	value func(any) (string, error),
) (template2.Template, error) {
	if tmpl == nil {
		tmpl = template2.NewText(template.New("validatorJa"))
	}

	tmpl.Funcs(template.FuncMap{
		"join":  strings.Join,
		"type":  Type,
		"value": value,
	})

	return tmpl.Parse(Ja)
}
