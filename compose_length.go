package validator

const LengthName = "Length"

type ComposeLength[Vr Validator[S], S ~[]V | ~string | ~map[K]V | chan V, K comparable, V any] struct {
	ValidatorT Vr
	Length     Validator[int]
}

func NewComposeLength[Vr Validator[S], S ~[]V | ~string | ~map[K]V | chan V, K comparable, V any](
	validator Vr,
	length Validator[int],
) *ComposeLength[Vr, S, K, V] {

	result := &ComposeLength[Vr, S, K, V]{
		ValidatorT: validator,
		Length:     length,
	}

	return result
}

func (this *ComposeLength[Vr, S, K, V]) Name() string {

	return LengthName
}

func (this *ComposeLength[Vr, S, K, V]) Validate(data S) (err error) {

	err = this.Length.Validate(len(data))
	if err == nil {
		return nil
	}

	return NewErrorValidator[Vr](this.ValidatorT, data, err)
}
