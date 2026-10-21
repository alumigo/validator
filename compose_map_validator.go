package validator

import "github.com/alumigo/errors"

type ComposeMapValidatable[M ~map[K]V, K comparable, V any] struct {
	ComposeValidator[M]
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

func (this *ComposeMapValidatable[M, K, V]) ValidateAny(value any) error {

	switch asserted := value.(type) {
	case M:
		return this.Validate(asserted)
	case map[K]V:
		return this.Validate(asserted)
	default:
		return errors.NewTypeFromValue(M{}, value)
	}

}
