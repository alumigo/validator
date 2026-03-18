package validator

import "github.com/aeralia/errors/errors"

type ComposeSliceValidatable[S ~[]Type, Type any] struct {
	ComposeValidatorT[S]
}

func (receiver *ComposeSliceValidatable[S, E]) Validatable(data any) (ok bool) {

	switch data.(type) {
	case S:
		return true
	case []E:
		return true
	default:
		return false
	}

}

func (this *ComposeSliceValidatable[S, E]) Validate(value any) error {

	switch asserted := value.(type) {
	case S:
		return this.ValidateT(asserted)
	case []E:
		return this.ValidateT(asserted)
	default:
		return errors.NewTypeFromValue(S{}, value, nil)
	}

}
