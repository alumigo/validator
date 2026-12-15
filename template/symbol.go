package template

import (
	"text/template"

	template2 "github.com/alumigo/template"
	"github.com/alumigo/validator"
)

func NewSymbol(tmpl template2.Template) (template2.Template, error) {

	if tmpl == nil {
		tmpl = template2.NewText(template.New(validator.SymbolName))
	}

	return tmpl.Parse(Symbol)
}
