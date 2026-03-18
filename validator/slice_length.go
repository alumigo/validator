package validator

import (
	validator_error "github.com/aeralia/validator/errors"
)

type SliceLengthErrorCode string

type SliceLength[S ~[]E, E any] struct {
	Length ValidatorT[int]
	//ComposeValidator[S]

	ComposeSliceValidatable[S, E]
	ComposeTargetT[S]
}

func NewSliceLength[S ~[]E, E any](validator ValidatorT[int]) *SliceLength[S, E] {

	result := &SliceLength[S, E]{
		Length: validator,
	}

	result.ComposeValidatorT = result

	return result
}

//func (receiver *SliceLength[S, E]) Validatable(data any) (ok bool) {
//
//	switch data.(type) {
//	case S:
//		return true
//	case []E:
//		return true
//	default:
//		return false
//	}
//
//}

func (receiver *SliceLength[S, E]) Name() string {

	return "SliceLength"
}

// func (receiver *SliceLength[S, E]) Validate(data any) (err error) {
//
//	switch asserted := data.(type) {
//	case S:
//		return receiver.ValidateT(asserted)
//	case []E:
//		return receiver.ValidateT(asserted)
//	default:
//		var zero S
//		return errors.NewTypeFromValue(zero, data, nil)
//
//	}
//
// }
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
}
