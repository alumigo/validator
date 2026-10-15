package template

import (
	"text/template"

	template2 "github.com/alumigo/strings/template"
)

func NewStringLength(
	tmpl template2.Template,
	valueCallback func(v any) (string, error),
) (template2.Template, error) {

	if tmpl == nil {
		tmpl = template2.NewText(template.New("validator:stringLength"))
	}

	tmpl.Funcs(template.FuncMap{
		"value": valueCallback,
	})

	return tmpl.Parse(StringLength)
}
