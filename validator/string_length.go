package validator

import (
	validator_error "github.com/aeralia/validator/errors"
)

type StringLengthErrorCode string

type StringLength struct {
	Length ValidatorT[int]

	ComposeValidator[string]
	ComposeValidatable[string]
}

func NewStringsLength(validator ValidatorT[int]) *StringLength {

	result := &StringLength{
		Length: validator,
	}

	result.ComposeValidator = ComposeValidator[string]{
		ComposeValidatorT: result,
	}
	result.ComposeValidatable = ComposeValidatable[string]{
		ComposeValidatorT: result,
	}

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
	//return validator_error.NewValidator(
	//	validator_error.OptValidator(receiver),
	//	validator_error.OptValue(data),
	//	validator_error.OptPrevious(err),
	//)
}
