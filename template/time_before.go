package template

import (
	"text/template"
	"time"

	template2 "github.com/alumigo/template"
	"github.com/alumigo/validator"
)

func NewTimeBefore(
	tmpl template2.Template,
	timeFormat string,
) (template2.Template, error) {

	if tmpl == nil {
		tmpl = template2.NewText(template.New(validator.TimeBeforeName))
	}

	tmpl.Funcs(template.FuncMap{
		"value": func(value time.Time) string {
			return value.Format(timeFormat)
		},
	})

	return tmpl.Parse(TimeBefore)
}
