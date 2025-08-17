package validator

import (
	"github.com/aeralia/number/number"
	validator_error "github.com/aeralia/validator/errors"
)

type Minimum[Type number.Number] struct {
	Minimum   Type
	Exclusive bool
}

func NewMinimum[Type number.Number](
	minimum Type,
	exclusive bool,
) *Minimum[Type] {

	return &Minimum[Type]{
		Minimum:   minimum,
		Exclusive: exclusive,
	}
}
func (receiver *Minimum[Type]) Name() string {
	return "Minimum"
}

func (receiver *Minimum[Type]) Zero() Type {
	return 0
}

func (receiver *Minimum[Type]) Validate(value Type) error {

	if value > receiver.Minimum {
		return nil
	}

	if !receiver.Exclusive && value == receiver.Minimum {
		return nil
	}

	return validator_error.NewValidator(func(v *validator_error.Validator) {
		v.Validator = receiver
		v.Value = value
	})
	//return validator_error.NewValidator(
	//	//validator_error.OptCode(validator_error.CodeMinimum),
	//	validator_error.OptValidator(receiver),
	//	validator_error.OptValue(value),
	//)

}
