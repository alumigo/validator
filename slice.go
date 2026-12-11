package validator

import (
	"strconv"

	"github.com/alumigo/errors"
)

const SliceName = "Slice"

type Slice[S ~[]Type, Type any] struct {
	Value Validators[Type]
	ComposeSliceValidatable[S, Type]
	ComposeTarget[S]
}

func NewSlice[S ~[]Type, Type any](validator ...Validator[Type]) *Slice[S, Type] {

	result := &Slice[S, Type]{
		Value: validator,
	}

	result.ComposeValidator = result

	return result
}

func (receiver *Slice[S, Type]) Name() string {
	return SliceName
}

func (receiver *Slice[S, Type]) Validate(data S) error {

	errs := make(errors.Map, len(data))

	for i, element := range data {

		e := receiver.Value.Validate(element)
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
