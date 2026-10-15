package template

import (
	"strings"
	"text/template"

	template2 "github.com/alumigo/strings/template"
)

func NewEn(
	tmpl template2.Template,
	Type func(any) (string, error),
	value func(any) (string, error),
) (template2.Template, error) {

	if tmpl == nil {
		tmpl = template2.NewText(template.New("validatorEn"))
	}

	tmpl.Funcs(template.FuncMap{
		"join":  strings.Join,
		"type":  Type,
		"value": value,
	})

	return tmpl.Parse(En)
}
