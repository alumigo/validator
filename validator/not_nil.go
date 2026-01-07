package validator

import (
	validator_error "github.com/aeralia/validator/errors"
)

type NotNil[Type any] struct {
	Value Validator[Type]
}

func NewNotNil[Type any]() *NotNil[Type] {

	return NewNotNilWithValue[Type](nil)
}

func NewNotNilWithValue[Type any](value Validator[Type]) *NotNil[Type] {

	return &NotNil[Type]{
		Value: value,
	}
}

func (receiver *NotNil[Type]) Name() string {
	return "NotNil"
}

func (receiver *NotNil[Type]) Validate(data *Type) error {

	if data == nil {

		return validator_error.NewValidator(
			receiver,
			data,
			nil,
			nil,
		)
	}

	if receiver.Value != nil {

		return receiver.Value.Validate(*data)
	}

	return nil

}
