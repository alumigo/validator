package validator

import (
	validator_error "github.com/aeralia/validator/errors"
)

type SliceLengthErrorCode string

//const SliceLengthErrorCodeInvalidLength SliceLengthErrorCode = "SLICE_LENGTH:INVALID_LENGTH"

type SliceLength[Type any] struct {
	Length Validator[int]
}

func NewSlicesLength[Type any](validator Validator[int]) *SliceLength[Type] {
	return &SliceLength[Type]{
		Length: validator,
	}
}

func (receiver *SliceLength[Type]) Name() string {
	return "SliceLength"
}

func (receiver *SliceLength[Type]) Validate(data []Type) (err error) {

	err = receiver.Length.Validate(len(data))
	if err == nil {

		return nil
	}

	return validator_error.NewValidator(func(v *validator_error.Validator) {
		v.Validator = receiver
		v.Previous = err
		v.Value = data
	})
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

	//e := &err2.Validator{}
	//e.PreviousError = []error{err}
	//return e
}
