package validator

import (
	errors "github.com/alumigo/errors"
)

type ErrorValidator struct {
	errors.PreviousError
	Value     any
	Expect    any
	Validator ErrorNamed
}

func NewErrorValidator(
	validator ErrorNamed,
	value any,
	expect any,
	previous error,
) error {

	result := &ErrorValidator{
		Validator: validator,
		Value:     value,
		Expect:    expect,
		Previous:  previous,
	}

	return result
}

func (receiver *ErrorValidator) Error() string {

	return receiver.Validator.Name()
}
