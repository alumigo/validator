package translatable

import (
	"bytes"
	"text/template"

	"github.com/aeralia/i18n/translatable"
	errors2 "github.com/aeralia/validator/errors"
)

type ValidatorParam struct {
	Error     *errors2.Validator
	Translate func(error) (any, error)
}

type Validator struct {
	*template.Template
	translatable.ComposeTranslate[ValidatorParam]
}

func NewValidator(template *template.Template) *Validator {
	result := &Validator{
		Template: template,
	}

	result.ComposeTranslatableT = result

	return result
}

func (this *Validator) TranslateT(arguments ValidatorParam) (string, error) {

	buffer := &bytes.Buffer{}
	err := this.ExecuteTemplate(buffer, arguments.Error.Validator.Name(), arguments)

	return buffer.String(), err
}
