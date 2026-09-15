package validator

import (
	validator_error "github.com/alumigo/validator/errors"
)

type NotEmpty[Type comparable] struct {
	Empty Type

	ComposeTargetT[Type]
	ComposeValidatable[Type]
	ComposeValidate[Type]
}

func NewNotEmpty[Type comparable]() *NotEmpty[Type] {

	result := &NotEmpty[Type]{}

	result.ComposeValidatable.ComposeValidatorT = result
	result.ComposeValidate.ComposeValidatorT = result

	return result
}

func (receiver *NotEmpty[Type]) Name() string {
	return "NotEmpty"
}

func (receiver *NotEmpty[Type]) ValidateT(data Type) error {

	if receiver.Empty != data {
		return nil
	}

	return validator_error.NewValidator(
		receiver,
		data,
		nil,
		nil,
	)

}
