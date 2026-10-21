package validator

import "github.com/alumigo/errors"

type ComposeSliceValidatable[S ~[]Type, Type any] struct {
	ComposeValidator[S]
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

func (this *ComposeSliceValidatable[S, E]) ValidateAny(value any) error {

	switch asserted := value.(type) {
	case S:
		return this.Validate(asserted)
	case []E:
		return this.Validate(asserted)
	default:
		return errors.NewTypeFromValue(S{}, value)
	}

}
