package validator

import (
	validator_error "github.com/aeralia/validator/errors"
)

type MapLengthErrorCode string

//const MapLengthErrorCodeInvalidLength MapLengthErrorCode = "SLICE_LENGTH:INVALID_LENGTH"

type MapLength[K comparable, V any] struct {
	Length ValidatorT[int]

	ComposeValidator[map[K]V]
	ComposeValidatable[map[K]V]
}

func NewMapLength[K comparable, V any](validator ValidatorT[int]) *MapLength[K, V] {

	result := &MapLength[K, V]{
		Length: validator,
	}
	result.ComposeValidator = ComposeValidator[map[K]V]{
		ComposeValidatorT: result,
	}
	result.ComposeValidatable = ComposeValidatable[map[K]V]{
		ComposeValidatorT: result,
	}
	return result
}

func (receiver *MapLength[K, V]) Name() string {
	return "MapLength"
}

func (receiver *MapLength[K, V]) ValidateT(data map[K]V) (err error) {

	err = receiver.Length.ValidateT(len(data))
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

	//e := &err2.ValidatorT{}
	//e.PreviousError = []error{err}
	//return e
}
