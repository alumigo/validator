package validator

import (
	"github.com/aeralia/errors/errors"
	validator_error "github.com/aeralia/validator/errors"
)

type SliceLengthErrorCode string

//const SliceLengthErrorCodeInvalidLength SliceLengthErrorCode = "SLICE_LENGTH:INVALID_LENGTH"

type SliceLength[S ~[]E, E any] struct {
	Length ValidatorT[int]

	ComposeValidator[S]
	//ComposeValidatable[[]Type]
}

func NewSliceLength[S ~[]E, E any](validator ValidatorT[int]) *SliceLength[S, E] {

	result := &SliceLength[S, E]{
		Length: validator,
	}

	result.ComposeValidator = ComposeValidator[S]{
		ComposeValidatorT: result,
	}
	//result.ComposeValidatable = ComposeValidatable[[]Type]{
	//	ComposeValidatorT: result,
	//}

	return result
}

func (receiver *SliceLength[S, E]) Validatable(data any) (ok bool) {

	switch data.(type) {
	case S:
		return true
	case []E:
		return true
	default:
		return false

	}
	//_, ok = data.(S)
	//if !ok {
	//	_, ok = data.([]E)
	//}
	//return
}

func (receiver *SliceLength[S, E]) Name() string {

	return "SliceLength"
}

func (receiver *SliceLength[S, E]) Validate(data any) (err error) {

	switch asserted := data.(type) {
	case S:
		return receiver.ValidateT(asserted)
	case []E:
		return receiver.ValidateT(asserted)
	default:
		var zero S
		return errors.NewTypeFromValue(zero, data, nil)

	}

}
func (receiver *SliceLength[S, E]) ValidateT(data S) (err error) {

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
	//	//validator_error.OptCode(validator_error.CodeSliceLength),
	//	validator_error.OptValidator(receiver),
	//	validator_error.OptPrevious(err),
	//	validator_error.OptValue(data),
	//)

	//return err2.NewValidator(
	//	err2.OptCode(err2.CodeSliceLength),
	//	err2.OptValidator(receiver),
	//	err2.OptPrevious(err),
	//)

	//e := &err2.ValidatorT{}
	//e.PreviousError = []error{err}
	//return e
}
