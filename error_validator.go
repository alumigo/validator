package validator

import (
	"fmt"

	errors "github.com/alumigo/errors"
)

type ErrorValidator[V ValidatorAny] struct {
	errors.PreviousError
	value     any
	validator V
}

func NewErrorValidator[V ValidatorAny](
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

	return fmt.Sprintf("Validator error: %T, %s", receiver.validator, receiver.PreviousError.Error())
}

func (receiver *ErrorValidator[V]) Validator() ValidatorAny {

	return receiver.validator
}

func (receiver *ErrorValidator[V]) Value() any {

	return receiver.value
}
