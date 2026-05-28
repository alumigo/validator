package validator

import (
	validator_error "github.com/aeralia/validator/errors"
)

type SliceLengthErrorCode string

type SliceLength[S ~[]E, E any] struct {
	Length ValidatorT[int]

	ComposeSliceValidatable[S, E]
	ComposeTargetT[S]
}

func NewSliceLength[S ~[]E, E any](validator ValidatorT[int]) *SliceLength[S, E] {

	result := &SliceLength[S, E]{
		Length: validator,
	}

	result.ComposeValidatorT = result

	return result
}

func (receiver *SliceLength[S, E]) Name() string {

	return "SliceLength"
}

func (receiver *SliceLength[S, E]) ValidateT(data S) (err error) {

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
