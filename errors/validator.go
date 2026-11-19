package errors

import (
	"fmt"

	errors "github.com/alumigo/errors"
)

type ErrorValidator struct {
	errors.PreviousError
	value     any
	validator ValidatorAny
}

func NewValidator(
	validator ValidatorAny,
	value any,
	previous error,
) error {

	result := &ErrorValidator{
		validator: validator,
		value:     value,
		Previous:  previous,
	}

	return result
}

func (receiver *ErrorValidator) Error() string {

	return fmt.Sprintf("Validator error: %T, %s", receiver.validator, receiver.PreviousError.Error())
}

func (receiver *ErrorValidator) Validator() ValidatorAny {

	return receiver.validator
}

func (receiver *ErrorValidator) Value() any {

	return receiver.value
}
