package validator

import (
	"github.com/aeralia/number/number"
	validator_error "github.com/aeralia/validator/errors"
)

type Maximum[Type number.Number] struct {
	Maximum   Type
	Exclusive bool

	ComposeValidator[Type]
	ComposeValidatable[Type]
}

func NewMaximum[Type number.Number](
	maximum Type,
	exclusive bool,
) *Maximum[Type] {

	result := &Maximum[Type]{
		Maximum:   maximum,
		Exclusive: exclusive,
	}
	result.ComposeValidator = ComposeValidator[Type]{
		ComposeValidatorT: result,
	}
	result.ComposeValidatable = ComposeValidatable[Type]{
		ComposeValidatorT: result,
	}

	return result
}

func (receiver *Maximum[Type]) Name() string {
	return "Maximum"
}

func (receiver *Maximum[Type]) Zero() Type {
	return 0
}

func (receiver *Maximum[Type]) ValidateT(value Type) error {

	if value < receiver.Maximum {
		return nil
	}

	if !receiver.Exclusive && value == receiver.Maximum {
		return nil
	}

	return validator_error.NewValidator(
		receiver,
		value,
		nil,
		nil,
	)

	//return validator_error.NewValidator(
	//	//validator_error.OptCode(validator_error.CodeMaximum),
	//	validator_error.OptValidator(receiver),
	//	validator_error.OptValue(value),
	//)

}
