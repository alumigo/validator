package validator

import (
	"github.com/aeralia/number/number"
	validator_error "github.com/aeralia/validator/errors"
)

type Maximum[Type number.Number] struct {
	Maximum   Type
	Exclusive bool
}

func NewMaximum[Type number.Number](
	maximum Type,
	exclusive bool,
) *Maximum[Type] {

	return &Maximum[Type]{
		Maximum:   maximum,
		Exclusive: exclusive,
	}
}

func (receiver *Maximum[Type]) Name() string {
	return "Maximum"
}

func (receiver *Maximum[Type]) Zero() Type {
	return 0
}

func (receiver *Maximum[Type]) Validate(value Type) error {

	if value < receiver.Maximum {
		return nil
	}

	if !receiver.Exclusive && value == receiver.Maximum {
		return nil
	}

	return validator_error.NewValidator(func(v *validator_error.Validator) {
		v.Validator = receiver
		v.Value = value
	})

	//return validator_error.NewValidator(
	//	//validator_error.OptCode(validator_error.CodeMaximum),
	//	validator_error.OptValidator(receiver),
	//	validator_error.OptValue(value),
	//)

}
