package template

import (
	"strings"
	"text/template"

	template2 "github.com/alumigo/template"
	"github.com/alumigo/validator"
)

func NewFileHeaderLength(
	tmpl template2.Template,
) (template2.Template, error) {

	if tmpl == nil {
		tmpl = template2.NewText(template.New(validator.FileHeaderLengthName))
	}

	tmpl.Funcs(template.FuncMap{
		"join": strings.Join,
	})

	return tmpl.Parse(FileHeaderLength)
}
