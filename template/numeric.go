package template

import (
	"text/template"

	template2 "github.com/alumigo/template"
	"github.com/alumigo/validator"
)

func NewNumeric(tmpl template2.Template) (template2.Template, error) {

	if tmpl == nil {
		tmpl = template2.NewText(template.New(validator.NumericName))
	}

	return tmpl.Parse(Numeric)
}
