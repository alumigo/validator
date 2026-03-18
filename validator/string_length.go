package validator

import (
	validator_error "github.com/aeralia/validator/errors"
)

type StringLengthErrorCode string

type StringLength struct {
	Length ValidatorT[int]

	ComposeTargetT[string]
	ComposeValidatable[string]
	ComposeValidate[string]
}

func NewStringsLength(validator ValidatorT[int]) *StringLength {

	result := &StringLength{
		Length: validator,
	}

	result.ComposeValidatable.ComposeValidatorT = result
	result.ComposeValidate.ComposeValidatorT = result

	return result
}

func (receiver *StringLength) Name() string {
	return "StringLength"
}

func (receiver *StringLength) ValidateT(data string) (err error) {

	err = receiver.Length.ValidateT(len(data))
	if err == nil {

		return nil
	}

	return validator_error.NewValidator(
		receiver,
		data,
		nil,
		err,
	)

}
