package errors

import (
	errors "github.com/alumigo/errors"
)

type Validator struct {
	errors.PreviousError
	Value     any
	Expect    any
	Validator Named
}

func NewValidator(
	validator Named,
	value any,
	expect any,
	previous error,
) error {

	result := &Validator{
		Validator: validator,
		Value:     value,
		Expect:    expect,
		//PreviousError: errors.PreviousError{
		Previous: previous,
		//},
	}

	return result
}

func (receiver *Validator) Error() string {

	return receiver.Validator.Name()
}
