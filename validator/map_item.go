package validator

import (
	"fmt"

	validator_error "github.com/aeralia/validator/errors"
)

//const SliceLengthErrorCodeInvalidLength SliceLengthErrorCode = "SLICE_LENGTH:INVALID_LENGTH"

type MapItem[K comparable, V any] struct {
	Value Validator[V]
}

func NewMapItem[K comparable, V any](validator Validator[V]) *MapItem[K, V] {

	return &MapItem[K, V]{
		Value: validator,
	}
}

func (receiver *MapItem[K, V]) Name() string {
	return "MapItem"
}

func (receiver *MapItem[K, V]) Validate(data map[K]V) error {

	errs := make(map[string]error, len(data))

	for i, element := range data {

		e := receiver.Value.Validate(element)
		if e == nil {
			continue
		}

		errs[fmt.Sprint(i)] = e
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
