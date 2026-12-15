package errors

import (
	"fmt"
	"strings"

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

	messages := make([]string, 0, 2)
	messages = append(messages, fmt.Sprintf("Validator error: %T", receiver.validator))

	prev := receiver.PreviousError.Error()
	if prev != "" {
		messages = append(messages, prev)
	}

	return strings.Join(messages, ", ") + "."
}

func (receiver *Validator) Validator() ValidatorAny {

	return receiver.validator
}

func (receiver *Validator) Value() any {

	return receiver.value
}
