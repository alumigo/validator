package validator

import (
	validator_error "github.com/aeralia/validator/errors"
)

type SliceLengthErrorCode string

//const SliceLengthErrorCodeInvalidLength SliceLengthErrorCode = "SLICE_LENGTH:INVALID_LENGTH"

type SliceLength[Type any] struct {
	Length ValidatorT[int]

	ComposeValidator[[]Type]
	ComposeValidatable[[]Type]
}

func NewSliceLength[Type any](validator ValidatorT[int]) *SliceLength[Type] {

	result := &SliceLength[Type]{
		Length: validator,
	}

	result.ComposeValidator = ComposeValidator[[]Type]{
		ComposeValidatorT: result,
	}
	result.ComposeValidatable = ComposeValidatable[[]Type]{
		ComposeValidatorT: result,
	}

	return result
}

func (receiver *SliceLength[Type]) Name() string {
	return "SliceLength"
}

func (receiver *SliceLength[Type]) ValidateT(data []Type) (err error) {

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
	//	//validator_error.OptCode(validator_error.CodeSliceLength),
	//	validator_error.OptValidator(receiver),
	//	validator_error.OptPrevious(err),
	//	validator_error.OptValue(data),
	//)

	//return err2.NewValidator(
	//	err2.OptCode(err2.CodeSliceLength),
	//	err2.OptValidator(receiver),
	//	err2.OptPrevious(err),
	//)

	//e := &err2.ValidatorT{}
	//e.PreviousError = []error{err}
	//return e
}
