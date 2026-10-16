package validator

import (
	"strconv"

	"github.com/alumigo/errors"
)

const SliceName = "Slice"

type Slice[S ~[]Type, Type any] struct {
	Value ValidatorT[Type]
	ComposeSliceValidatable[S, Type]
	ComposeTargetT[S]
}

func NewSlice[S ~[]Type, Type any](validator ValidatorT[Type]) *Slice[S, Type] {

	result := &Slice[S, Type]{
		Value: validator,
	}

	result.ComposeValidatorT = result

	return result
}

func (receiver *Slice[S, Type]) Name() string {
	return SliceName
}

func (receiver *Slice[S, Type]) ValidateT(data S) error {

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
