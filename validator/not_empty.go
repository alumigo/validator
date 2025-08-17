package validator

import (
	validator_error "github.com/aeralia/validator/errors"
)

type NotEmpty[Type comparable] struct {
	empty Type
}

func NewNotEmpty[Type comparable]() *NotEmpty[Type] {

	return &NotEmpty[Type]{
		empty: *new(Type),
	}
}

func (receiver *NotEmpty[Type]) Name() string {
	return "NotEmpty"
}

func (receiver *NotEmpty[Type]) Zero() Type {
	return receiver.empty
}

func (receiver *NotEmpty[Type]) Validate(data Type) error {

	if receiver.empty != data {
		return nil
	}

	return validator_error.NewValidator(func(v *validator_error.Validator) {
		v.Validator = receiver
		v.Value = data
	})
	//return validator_error.NewValidator(
	//	//validator_error.OptCode(validator_error.CodeNotEmpty),
	//	validator_error.OptValidator(receiver),
	//	validator_error.OptValue(data),
	//)
}
