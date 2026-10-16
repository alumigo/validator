package template

import (
	"text/template"

	template2 "github.com/alumigo/strings/template"
	"github.com/alumigo/validator"
)

func NewLength(
	tmpl template2.Template,
	typeCallback func(v any) (string, error),
) (template2.Template, error) {

	if tmpl == nil {
		tmpl = template2.NewText(template.New("validator:" + validator.LengthName))
	}

	tmpl.Funcs(template.FuncMap{
		"type": typeCallback,
	})

	return tmpl.Parse(Length)
}
