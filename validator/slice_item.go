package validator

import (
	"strconv"

	validator_error "github.com/aeralia/validator/errors"
)

//const SliceLengthErrorCodeInvalidLength SliceLengthErrorCode = "SLICE_LENGTH:INVALID_LENGTH"

type SliceItem[Type any] struct {
	Length Validator[Type]
}

func NewSliceItem[Type any](validator Validator[Type]) *SliceItem[Type] {

	return &SliceItem[Type]{
		Length: validator,
	}
}

func (receiver *SliceItem[Type]) Name() string {
	return "SliceItem"
}

func (receiver *SliceItem[Type]) Validate(data []Type) error {

	errs := make(map[string]error, len(data))

	for i, element := range data {

		e := receiver.Length.Validate(element)
		if e == nil {
			continue
		}

		errs[strconv.Itoa(i)] = e
	}

	if len(errs) > 0 {

		//err := validator_error.NewValidator(
		//	//validator_error.OptCode(validator_error.CodeSliceItem),
		//	validator_error.OptValidator(receiver),
		//)
		err := validator_error.NewValidator(func(v *validator_error.Validator) {
			v.Validator = receiver
		})

		return append(
			validator_error.Validators{err},
			validator_error.Map(errs),
		)
	}

	return nil

}
