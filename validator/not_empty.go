package validator

import (
	validator_error "github.com/aeralia/validator/errors"
)

type NotEmpty[Type comparable] struct {
	Empty Type

	ComposeValidator[Type]
	ComposeValidatable[Type]
}

func NewNotEmpty[Type comparable]() *NotEmpty[Type] {

	result := &NotEmpty[Type]{}

	result.ComposeValidator = ComposeValidator[Type]{
		ComposeValidatorT: result,
	}
	result.ComposeValidatable = ComposeValidatable[Type]{
		ComposeValidatorT: result,
	}

	return result
}

func (receiver *NotEmpty[Type]) Name() string {
	return "NotEmpty"
}

func (receiver *NotEmpty[Type]) Zero() Type {
	return receiver.Empty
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
	//return validator_error.NewValidator(
	//	//validator_error.OptCode(validator_error.CodeNotEmpty),
	//	validator_error.OptValidator(receiver),
	//	validator_error.OptValue(data),
	//)
}
