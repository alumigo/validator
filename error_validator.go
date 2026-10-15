package validator

import (
	errors "github.com/alumigo/errors"
)

type ErrorValidator[V Validator] struct {
	errors.PreviousError
	Value     any
	Validator V
}

func NewErrorValidator[V Validator](
	validator V,
	value any,
	previous error,
) error {

	result := &ErrorValidator[V]{
		Validator: validator,
		Value:     value,
		Previous:  previous,
	}

	return result
}

func (receiver *ErrorValidator[V]) Error() string {

	// TODO
	return "receiver.Validator.Name()"
}
