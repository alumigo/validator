package template

import (
	"fmt"
	"reflect"
	"strings"
	"text/template"

	template2 "github.com/alumigo/template"
	"github.com/alumigo/validator"
)

func NewInListJoin(val any, sep string) string {

	rv := reflect.ValueOf(val)
	l := rv.Len()
	results := []string{}
	for i := range l {
		results = append(results, fmt.Sprint(rv.Index(i).Interface()))
	}

	return strings.Join(results, sep)
}

func NewInList(
	tmpl template2.Template,
) (template2.Template, error) {

	if tmpl == nil {
		tmpl = template2.NewText(template.New(validator.InListName))
	}

	tmpl.Funcs(template.FuncMap{
		"join": NewInListJoin,
	})

	return tmpl.Parse(InList)
}
