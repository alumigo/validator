package validator

import (
	validator_error "github.com/alumigo/validator/errors"
)

type MapLengthErrorCode string

type MapLength[M ~map[K]V, K comparable, V any] struct {
	Length ValidatorT[int]

	ComposeMapValidatable[M, K, V]
	ComposeTargetT[M]
}

func NewMapLength[M ~map[K]V, K comparable, V any](validator ValidatorT[int]) *MapLength[M, K, V] {

	result := &MapLength[M, K, V]{
		Length: validator,
	}
	result.ComposeValidatorT = result

	return result
}

func (this *MapLength[M, K, V]) Name() string {
	return "MapLength"
}

func (this *MapLength[M, K, V]) ValidateT(data M) (err error) {

	err = this.Length.ValidateT(len(data))
	if err == nil {

		return nil
	}

	return validator_error.NewValidator(
		this,
		data,
		nil,
		err,
	)

}
