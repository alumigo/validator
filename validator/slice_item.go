package validator

import (
	"strconv"

	"github.com/aeralia/errors/errors"
)

//const SliceLengthErrorCodeInvalidLength SliceLengthErrorCode = "SLICE_LENGTH:INVALID_LENGTH"

type SliceItem[Type any] struct {
	Value ValidatorT[Type]

	ComposeValidator[[]Type]
	ComposeValidatable[[]Type]
}

func NewSliceItem[Type any](validator ValidatorT[Type]) *SliceItem[Type] {

	result := &SliceItem[Type]{
		Value: validator,
	}

	result.ComposeValidator = ComposeValidator[[]Type]{
		ComposeValidatorT: result,
	}
	result.ComposeValidatable = ComposeValidatable[[]Type]{
		ComposeValidatorT: result,
	}

	return result
}

func (receiver *SliceItem[Type]) Name() string {
	return "SliceItem"
}

func (receiver *SliceItem[Type]) ValidateT(data []Type) error {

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
