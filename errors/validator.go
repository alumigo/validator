package errors

import (
	"fmt"

	errors "github.com/alumigo/errors"
)

type Validator struct {
	errors.PreviousError
	value     any
	validator ValidatorAny
}

func NewValidator(
	validator ValidatorAny,
	value any,
	previous error,
) error {

	result := &Validator{
		validator: validator,
		value:     value,
		Previous:  previous,
	}

	return result
}

func (receiver *Validator) Error() string {

	return fmt.Sprintf("Validator error: %T, %s", receiver.validator, receiver.PreviousError.Error())
}

func (receiver *Validator) Validator() ValidatorAny {

	return receiver.validator
}

func (receiver *Validator) Value() any {

	return receiver.value
}
