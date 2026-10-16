package template

import (
	"strings"
	"text/template"

	template2 "github.com/alumigo/strings/template"
)

func NewInList(
	tmpl template2.Template,
) (template2.Template, error) {

	if tmpl == nil {
		tmpl = template2.NewText(template.New("validator:inList"))
	}

	tmpl.Funcs(template.FuncMap{
		"join": strings.Join,
	})

	return tmpl.Parse(InList)
}
