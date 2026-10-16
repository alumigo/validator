package template

import (
	"text/template"

	template2 "github.com/alumigo/strings/template"
	"github.com/alumigo/validator"
)

func NewNotNil(
	tmpl template2.Template,
) (template2.Template, error) {

	if tmpl == nil {
		tmpl = template2.NewText(template.New("validator:" + validator.NotNilName))
	}

	tmpl.Funcs(template.FuncMap{})

	return tmpl.Parse(NotNil)
}
