package validator

import "github.com/aeralia/errors/errors"

type ComposeMapValidatable[M ~map[K]V, K comparable, V any] struct {
	ComposeValidatorT[M]
}

func (receiver *ComposeMapValidatable[M, K, V]) Validatable(data any) (ok bool) {

	switch data.(type) {
	case M:
		return true
	case map[K]V:
		return true
	default:
		return false
	}

}

func (this *ComposeMapValidatable[M, K, V]) Validate(value any) error {

	switch asserted := value.(type) {
	case M:
		return this.ValidateT(asserted)
	case map[K]V:
		return this.ValidateT(asserted)
	default:
		return errors.NewTypeFromValue(M{}, value, nil)
	}

}
