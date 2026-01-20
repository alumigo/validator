package validator

import (
	"fmt"

	"github.com/aeralia/errors/errors"
)

//const SliceLengthErrorCodeInvalidLength SliceLengthErrorCode = "SLICE_LENGTH:INVALID_LENGTH"

type MapItem[K comparable, V any] struct {
	Value ValidatorT[V]

	ComposeValidator[map[K]V]
	ComposeValidatable[map[K]V]
}

func NewMapItem[K comparable, V any](validator ValidatorT[V]) *MapItem[K, V] {

	result := &MapItem[K, V]{
		Value: validator,
	}
	result.ComposeValidator = ComposeValidator[map[K]V]{
		ComposeValidatorT: result,
	}
	result.ComposeValidatable = ComposeValidatable[map[K]V]{
		ComposeValidatorT: result,
	}

	return result
}

func (receiver *MapItem[K, V]) Name() string {
	return "MapItem"
}

func (receiver *MapItem[K, V]) ValidateT(data map[K]V) error {

	errs := make(errors.Map, len(data))

	for i, element := range data {

		e := receiver.Value.ValidateT(element)
		if e == nil {
			continue
		}

		errs[fmt.Sprint(i)] = e
	}

	if len(errs) > 0 {

		return errs
	}

	return nil

}
