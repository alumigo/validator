package validator

import (
	"strconv"

	"github.com/aeralia/errors/errors"
)

type SliceItem[S ~[]Type, Type any] struct {
	Value ValidatorT[Type]
	ComposeSliceValidatable[S, Type]
	ComposeTargetT[S]
	//ComposeValidator[S]
	//ComposeValidatable[S]
}

func NewSliceItem[S ~[]Type, Type any](validator ValidatorT[Type]) *SliceItem[S, Type] {

	result := &SliceItem[S, Type]{
		Value: validator,
	}

	result.ComposeValidatorT = result
	//result.ComposeValidator = ComposeValidator[S]{
	//	ComposeValidatorT: result,
	//}
	//result.ComposeValidatable = ComposeValidatable[S]{
	//	ComposeValidatorT: result,
	//}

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

	}

	return nil

}
