package validator

import (
	"github.com/alumigo/validator/errors"
	"github.com/asaskevich/govalidator/v12"
)

const EmailName = "Email"

type Email struct {
	ComposeTarget[string]
	ComposeValidatable[string]
	ComposeValidate[string]
}

func NewEmail() *Email {

	result := &Email{}

	result.ComposeValidatable.ComposeValidator = result
	result.ComposeValidate.ComposeValidator = result

	return result
}

func (this *Email) Name() string {

	return EmailName
}

func (this *Email) Validate(value string) error {

	if govalidator.IsEmail(value) {
		return nil
	}

	return errors.NewValidator(this, value, nil)

}
