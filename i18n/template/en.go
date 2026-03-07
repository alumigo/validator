package template

import (
	"strings"
	template2 "text/template"
)

func NewEn(
	tmpl *template2.Template,
	Type func(any) (string, error),
	value func(any) (string, error),
) (*template2.Template, error) {

	if tmpl == nil {
		tmpl = template2.New("validator")
	}

	tmpl.Funcs(template2.FuncMap{
		"join":  strings.Join,
		"type":  Type,
		"value": value,
	})

	return tmpl.ParseFS(Template, "en.tpl")
}
