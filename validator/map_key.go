package validator

import (
	"fmt"

	validator_error "github.com/aeralia/validator/errors"
)

//const SliceLengthErrorCodeInvalidLength SliceLengthErrorCode = "SLICE_LENGTH:INVALID_LENGTH"

type MapKey[K comparable, V any] struct {
	Value Validator[K]
}

func NewMapKey[K comparable, V any](validator Validator[K]) *MapKey[K, V] {

	return &MapKey[K, V]{
		Value: validator,
	}
}

func (receiver *MapKey[K, V]) Name() string {
	return "MapKey"
}

func (receiver *MapKey[K, V]) Validate(data map[K]V) error {

	errs := make(map[string]error, len(data))

	for k := range data {

		e := receiver.Value.Validate(k)
		if e == nil {
			continue
		}

		errs[fmt.Sprint(k)] = e
	}

	if len(errs) > 0 {

		err := validator_error.NewValidator(receiver, nil, nil, nil)

		return append(
			validator_error.Validators{err},
			validator_error.Map(errs),
		)
	}

	return nil

}
