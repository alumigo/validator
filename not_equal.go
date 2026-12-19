package validator

import (
	"github.com/alumigo/number"
	"github.com/alumigo/validator/errors"
)

const NotEqualName = "NotEqual"

type NotEqual[Type number.Number] struct {
	Value Type

	ComposeTarget[Type]
	ComposeValidatable[Type]
	ComposeValidate[Type]
}

func NewNotEqual[Type number.Number](value Type) *NotEqual[Type] {

	result := &NotEqual[Type]{
		Value: value,
	}

	result.ComposeValidate.ComposeValidator = result

	return result
}

func (receiver *NotEqual[Type]) Name() string {

	return NotEqualName
}

func (receiver *NotEqual[Type]) Validate(value Type) error {

	if value != receiver.Value {

		return nil
	}

	return errors.NewValidator(receiver, value, nil)

}
