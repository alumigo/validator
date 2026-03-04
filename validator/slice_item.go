package validator

import (
	"strconv"

	"github.com/aeralia/errors/errors"
)

//const SliceLengthErrorCodeInvalidLength SliceLengthErrorCode = "SLICE_LENGTH:INVALID_LENGTH"

type SliceItem[S ~[]Type, Type any] struct {
	Value ValidatorT[Type]

	ComposeValidator[S]
	ComposeValidatable[S]
}

func NewSliceItem[S ~[]Type, Type any](validator ValidatorT[Type]) *SliceItem[S, Type] {

	result := &SliceItem[S, Type]{
		Value: validator,
	}

	result.ComposeValidator = ComposeValidator[S]{
		ComposeValidatorT: result,
	}
	result.ComposeValidatable = ComposeValidatable[S]{
		ComposeValidatorT: result,
	}

	return result
}

func (receiver *SliceItem[S, Type]) Name() string {
	return "SliceItem"
}

func (receiver *SliceItem[S, Type]) ValidateT(data S) error {

	errs := make(errors.Map, len(data))

	for i, element := range data {

		e := receiver.Value.ValidateT(element)
		if e == nil {
			continue
		}

		errs[strconv.Itoa(i)] = e
	}

	if len(errs) > 0 {

		return errs

		//err := validator_error.NewValidator(receiver, nil, nil, nil)
		//
		//return append(
		//	validator_error.ValidatorsT{err},
		//	validator_error.Map(errs),
		//)
	}

	return nil

}
