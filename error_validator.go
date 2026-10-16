package validator

import (
	"fmt"

	errors "github.com/alumigo/errors"
)

type ErrorValidator[V Validator] struct {
	errors.PreviousError
	value     any
	validator V
}

func NewErrorValidator[V Validator](
	validator V,
	value any,
	previous error,
) error {

	result := &ErrorValidator[V]{
		validator: validator,
		value:     value,
		Previous:  previous,
	}

	return result
}

func (receiver *ErrorValidator[V]) Error() string {

	return fmt.Sprintf("Validator error: %T, %v", receiver.validator, receiver.Previous)
}

func (receiver *ErrorValidator[V]) Validator() Validator {

	return receiver.validator
}

func (receiver *ErrorValidator[V]) Value() any {

	return receiver.value
}
