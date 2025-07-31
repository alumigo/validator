package validator

import (
	validator_error "github.com/aeralia/validator/errors"
)

type StringLengthErrorCode string

type StringsLength struct {
	Length Base[int]
}

func NewStringsLength(validator Base[int]) *StringsLength {
	return &StringsLength{
		Length: validator,
	}
}

func (receiver *StringsLength) Name() string {
	return "StringsLength"
}

func (receiver *StringsLength) Validate(data string) (err error) {

	err = receiver.Length.Validate(len(data))
	if err == nil {

		return nil
	}

	return validator_error.NewStd(
		validator_error.OptCode(validator_error.CodeStringLength),
		validator_error.OptValidator(receiver),
		validator_error.OptValue(data),
		validator_error.OptPrevious(err),
	)
}
