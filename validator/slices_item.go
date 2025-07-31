package validator

import (
	validator_error "github.com/aeralia/validator/errors"
	"strconv"
)

//const SliceLengthErrorCodeInvalidLength SliceLengthErrorCode = "SLICE_LENGTH:INVALID_LENGTH"

type SliceItem[Type any] struct {
	Length Base[Type]
}

func NewSliceItem[Type any](validator Base[Type]) *SliceItem[Type] {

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

		err := validator_error.NewStd(
			validator_error.OptCode(validator_error.CodeSliceItem),
			validator_error.OptValidator(receiver),
		)
		return append(validator_error.Errors{err}, validator_error.Mapped(errs).(validator_error.Errors)...)
	}

	return nil

}
