package validator

import (
	validator_error "github.com/aeralia/validator/errors"
)

type MapLengthErrorCode string

//const MapLengthErrorCodeInvalidLength MapLengthErrorCode = "SLICE_LENGTH:INVALID_LENGTH"

type MapLength[K comparable, V any] struct {
	Length Validator[int]
}

func NewMapLength[K comparable, V any](validator Validator[int]) *MapLength[K, V] {
	return &MapLength[K, V]{
		Length: validator,
	}
}

func (receiver *MapLength[K, V]) Name() string {
	return "MapLength"
}

func (receiver *MapLength[K, V]) Validate(data map[K]V) (err error) {

	err = receiver.Length.Validate(len(data))
	if err == nil {

		return nil
	}

	return validator_error.NewValidator(
		receiver,
		data,
		nil,
		err,
	)
	//return validator_error.NewValidator(
	//	//validator_error.OptCode(validator_error.CodeMapLength),
	//	validator_error.OptValidator(receiver),
	//	validator_error.OptPrevious(err),
	//	validator_error.OptValue(data),
	//)

	//return err2.NewValidator(
	//	err2.OptCode(err2.CodeMapLength),
	//	err2.OptValidator(receiver),
	//	err2.OptPrevious(err),
	//)

	//e := &err2.Validator{}
	//e.PreviousError = []error{err}
	//return e
}
