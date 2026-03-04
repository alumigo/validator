package validator

import (
	"fmt"

	"github.com/aeralia/errors/errors"
)

//const SliceLengthErrorCodeInvalidLength SliceLengthErrorCode = "SLICE_LENGTH:INVALID_LENGTH"

type MapKey[M ~map[K]V, K comparable, V any] struct {
	Value ValidatorT[K]

	ComposeValidator[M]
	ComposeValidatable[M]
}

func NewMapKey[M ~map[K]V, K comparable, V any](validator ValidatorT[K]) *MapKey[M, K, V] {

	result := &MapKey[M, K, V]{
		Value: validator,
	}
	result.ComposeValidator = ComposeValidator[M]{
		ComposeValidatorT: result,
	}
	result.ComposeValidatable = ComposeValidatable[M]{
		ComposeValidatorT: result,
	}

	return result
}

func (receiver *MapKey[M, K, V]) Name() string {
	return "MapKey"
}

func (receiver *MapKey[M, K, V]) ValidateT(data M) error {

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
