package validator

import (
	validator_error "github.com/aeralia/validator/errors"
)

type Key[Type any] struct {
	key       string
	Validator Validator[Type]
}

func NewKey[Type any](
	key string,
	validator Validator[Type],
) *Key[Type] {
	return &Key[Type]{
		key:       key,
		Validator: validator,
	}
}

func (receiver *Key[Type]) Name() string {
	return "GetKey"
}

func (receiver *Key[Type]) Unwrap() any {

	return receiver.Validator
}

func (receiver *Key[Type]) Key() string {

	return receiver.key
}

func (receiver *Key[Type]) Validate(value Type) error {

	err := receiver.Validator.Validate(value)
	if err == nil {

		return nil
	}

	//validatorError, ok := err.(validator_error.Error)
	//if ok {
	//	validatorError.PrependKey(receiver.key)
	//	return validatorError
	//}

	return validator_error.NewValidator(func(validator *validator_error.Validator) {
		validator.Previous = err
	})

	//return validator_error.NewValidator(
	//	//validator_error.OptKey(receiver.key),
	//	validator_error.OptPrevious(err),
	//)

}
