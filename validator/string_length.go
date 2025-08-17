package validator

import (
	validator_error "github.com/aeralia/validator/errors"
)

type StringLengthErrorCode string

type StringLength struct {
	Length Validator[int]
}

func NewStringsLength(validator Validator[int]) *StringLength {
	return &StringLength{
		Length: validator,
	}
}

func (receiver *StringLength) Name() string {
	return "StringLength"
}

func (receiver *StringLength) Validate(data string) (err error) {

	err = receiver.Length.Validate(len(data))
	if err == nil {

		return nil
	}

	return validator_error.NewValidator(func(v *validator_error.Validator) {
		v.Validator = receiver
		v.Value = data
		v.Previous = err
	})
	//return validator_error.NewValidator(
	//	validator_error.OptValidator(receiver),
	//	validator_error.OptValue(data),
	//	validator_error.OptPrevious(err),
	//)
}
