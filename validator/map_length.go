package validator

import (
	validator_error "github.com/aeralia/validator/errors"
)

type MapLengthErrorCode string

//const MapLengthErrorCodeInvalidLength MapLengthErrorCode = "SLICE_LENGTH:INVALID_LENGTH"

type MapLength[M ~map[K]V, K comparable, V any] struct {
	Length ValidatorT[int]

	ComposeValidator[M]
	ComposeValidatable[M]
}

func NewMapLength[M ~map[K]V, K comparable, V any](validator ValidatorT[int]) *MapLength[M, K, V] {

	result := &MapLength[M, K, V]{
		Length: validator,
	}
	result.ComposeValidator = ComposeValidator[M]{
		ComposeValidatorT: result,
	}
	result.ComposeValidatable = ComposeValidatable[M]{
		ComposeValidatorT: result,
	}
	return result
}

func (this *MapLength[M, K, V]) Name() string {
	return "MapLength"
}

func (this *MapLength[M, K, V]) Target() any {

	target := make(M)
	return target

}

func (receiver *MapLength[M, K, V]) Validatable(data any) (ok bool) {

	_, ok = data.(M)
	if !ok {
		_, ok = data.(map[K]V)
	}

	//maps.Clone()
	return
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
	//return validator_error.NewValidator(
	//	//validator_error.OptCode(validator_error.CodeMapLength),
	//	validator_error.OptValidator(this),
	//	validator_error.OptPrevious(err),
	//	validator_error.OptValue(data),
	//)

	//return err2.NewValidator(
	//	err2.OptCode(err2.CodeMapLength),
	//	err2.OptValidator(this),
	//	err2.OptPrevious(err),
	//)

	//e := &err2.ValidatorT{}
	//e.PreviousError = []error{err}
	//return e
}
