package translation

import (
	"fmt"
	"github.com/aeralia/i18n/i18n"
	validator_error "github.com/aeralia/validator/errors"
	"github.com/gookit/goutil/arrutil"
	"golang.org/x/text/language"
	"reflect"
	"strconv"
	"strings"
	"text/template"
)

func EnTypes(types []any) string {

	results := arrutil.Map[any](types, func(input any) (string, bool) {
		result := EnType(input)
		return result, len(result) > 0
	})

	results = arrutil.Unique(results)

	return strings.Join(results, " or ")
}

func EnType(val any) string {

	switch asserted := val.(type) {
	case string:
		return "string"
	case bool:
		return fmt.Sprintf("boolean %s", strconv.FormatBool(asserted))
	case int,
		int8,
		int16,
		int32,
		int64,
		uint,
		uint8,
		uint16,
		uint32,
		uint64,
		uintptr,
		float32,
		float64,
		complex64,
		complex128:
		return "number"
	}

	Type := reflect.TypeOf(val)

	if Type == nil {
		return ""
	}

	switch Type.Kind() {

	case reflect.Invalid:
		return ""

	case reflect.Array, reflect.Slice:

		valueType := EnType(Type.Elem())
		return fmt.Sprintf("list of %s", valueType)

	case reflect.Struct, reflect.Map:
		return "object"

	case reflect.Chan:
	case reflect.Func:
		return "function"

	case reflect.Interface:
		// TODO HANDLE ALSO REAL INTERFACE
		return "interface"

	case reflect.Pointer:
		if val == nil {
			return "empty"
		}

		return EnType(reflect.ValueOf(val).Elem().Interface())
		//return "pointer"

	case reflect.UnsafePointer:
		return ""
	}

	return ""

}

func NewEnTemplate() (templates map[validator_error.Code]string, functions template.FuncMap) {

	templates = map[validator_error.Code]string{
		//validator_error.CodeNotEmpty: `"{{type .Get}}" must not empty`,
		validator_error.CodeNotEmpty: `must not empty`,
		validator_error.CodeMaximum: `
			{{- "must lower " -}}
			{{if not .Validator.Exclusive}}
				{{- "or equal " -}}
			{{end}}
			{{- "than"}} {{.Validator.Maximum -}} {{- "" -}}
`,
		validator_error.CodeMinimum: `
			{{- "must greater " -}}
			{{if not .Validator.Exclusive}}
				{{- "or equal " -}}
			{{end}}
			{{- "than"}} {{.Validator.Minimum -}} {{- "" -}}
`,
		validator_error.CodeInList:           `must one of {{join .Validator.List ", "}}`,
		validator_error.CodeNotInList:        `must not one of {{join .Validator.List ", "}}`,
		validator_error.CodeBoolean:          "must a {{type .Get}}",
		validator_error.CodeType:             "must a {{type .Get}}",
		validator_error.CodeSliceItem:        "list item is invalid",
		validator_error.CodeSliceLength:      "list length is invalid, {{translate (.Previous).Code (.Previous)}}",
		validator_error.CodeStringLength:     "length is invalid, {{translate (.Previous).Code (.Previous)}}",
		validator_error.CodeFileHeaderLength: "file size is invalid",
		validator_error.CodeGroup:            "{{type .Get}} is invalid",
		validator_error.CodeGroupMap:         "{{type .Get}} is invalid",
		validator_error.CodeUndefined:        "{{.Error}}",
	}

	functions = template.FuncMap{
		"join":  strings.Join,
		"types": EnTypes,
		"type":  EnType,
	}

	return
}

func NewEn(onExecuteError func(err error)) *i18n.Template[validator_error.Code] {

	templateStrings, fn := NewEnTemplate()

	var result *i18n.Template[validator_error.Code]
	var err error

	fn["translate"] = func(key validator_error.Code, arg any) string {
		return result.Translate(key, arg)
	}

	result, err = i18n.NewTemplateString[validator_error.Code](
		language.English,
		templateStrings,
		fn,
		onExecuteError,
	)

	if err != nil {
		panic(err)
	}
	return result
	//return NewTemplate(result)
}
