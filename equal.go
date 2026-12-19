package validator

import (
	"github.com/alumigo/number"
	"github.com/alumigo/validator/errors"
)

const EqualName = "Equal"

type Equal[Type number.Number] struct {
	Value Type

	ComposeTarget[Type]
	ComposeValidatable[Type]
	ComposeValidate[Type]
}

func NewEqual[Type number.Number](value Type) *Equal[Type] {

	result := &Equal[Type]{
		Value: value,
	}

	result.ComposeValidate.ComposeValidator = result

	return result
}

func (receiver *Equal[Type]) Name() string {

	return EqualName
}

func (receiver *Equal[Type]) Validate(value Type) error {

	if value == receiver.Value {

		return nil
	}

	return errors.NewValidator(receiver, value, nil)

}
