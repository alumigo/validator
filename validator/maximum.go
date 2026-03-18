package validator

import (
	"github.com/aeralia/number/number"
	validator_error "github.com/aeralia/validator/errors"
)

type Maximum[Type number.Number] struct {
	Maximum   Type
	Exclusive bool

	ComposeTargetT[Type]
	ComposeValidatable[Type]
	ComposeValidate[Type]
}

func NewMaximum[Type number.Number](
	maximum Type,
	exclusive bool,
) *Maximum[Type] {

	result := &Maximum[Type]{
		Maximum:   maximum,
		Exclusive: exclusive,
	}

	result.ComposeValidatable.ComposeValidatorT = result
	result.ComposeValidate.ComposeValidatorT = result

	return result
}

func (receiver *Maximum[Type]) Name() string {

	return "Maximum"
}

//func (receiver *Maximum[Type]) Zero() Type {
//
//	return 0
//}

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

}
