package validator

import (
	"fmt"

	"github.com/aeralia/errors/errors"
)

//const SliceLengthErrorCodeInvalidLength SliceLengthErrorCode = "SLICE_LENGTH:INVALID_LENGTH"

type MapKey[K comparable, V any] struct {
	Value ValidatorT[K]

	ComposeValidator[map[K]V]
	ComposeValidatable[map[K]V]
}

func NewMapKey[K comparable, V any](validator ValidatorT[K]) *MapKey[K, V] {

	result := &MapKey[K, V]{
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

func (receiver *MapKey[K, V]) Name() string {
	return "MapKey"
}

func (receiver *MapKey[K, V]) ValidateT(data map[K]V) error {

	errs := make(errors.Map, len(data))

	for k := range data {

		e := receiver.Value.ValidateT(k)
		if e == nil {
			continue
		}

		errs[fmt.Sprint(k)] = e
	}

	if len(errs) > 0 {

		return errs
	}

	return nil

}
