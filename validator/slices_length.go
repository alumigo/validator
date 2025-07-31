package validator

import (
	validator_error "github.com/aeralia/validator/errors"
)

type SliceLengthErrorCode string

//const SliceLengthErrorCodeInvalidLength SliceLengthErrorCode = "SLICE_LENGTH:INVALID_LENGTH"

type SlicesLength[Type any] struct {
	Length Base[int]
}

func NewSlicesLength[Type any](validator Base[int]) *SlicesLength[Type] {
	return &SlicesLength[Type]{
		Length: validator,
	}
}

func (receiver *SlicesLength[Type]) Name() string {
	return "SlicesLength"
}

func (receiver *SlicesLength[Type]) Validate(data []Type) (err error) {

	err = receiver.Length.Validate(len(data))
	if err == nil {
		return nil
	}

	return validator_error.NewStd(
		validator_error.OptCode(validator_error.CodeSliceLength),
		validator_error.OptValidator(receiver),
		validator_error.OptPrevious(err),
		validator_error.OptValue(data),
	)

	//return err2.NewStd(
	//	err2.OptCode(err2.CodeSliceLength),
	//	err2.OptValidator(receiver),
	//	err2.OptPrevious(err),
	//)

	//e := &err2.Std{}
	//e.PreviousError = []error{err}
	//return e
}
