package validator

import (
	"github.com/aeralia/number/number"
	validator_error "github.com/aeralia/validator/errors"
)

type Minimum[Type number.Number] struct {
	Minimum   Type
	Exclusive bool

	ComposeValidator[Type]
	ComposeValidatable[Type]
}

func NewMinimum[Type number.Number](
	minimum Type,
	exclusive bool,
) *Minimum[Type] {

	result := &Minimum[Type]{
		Minimum:   minimum,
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

func (receiver *Minimum[Type]) Name() string {
	return "Minimum"
}

func (receiver *Minimum[Type]) Zero() Type {
	return 0
}

func (receiver *Minimum[Type]) ValidateT(value Type) error {

	if value > receiver.Minimum {
		return nil
	}

	if !receiver.Exclusive && value == receiver.Minimum {
		return nil
	}

	return validator_error.NewValidator(
		receiver,
		value,
		nil,
		nil,
	)
	//return validator_error.NewValidator(
	//	//validator_error.OptCode(validator_error.CodeMinimum),
	//	validator_error.OptValidator(receiver),
	//	validator_error.OptValue(value),
	//)

}
