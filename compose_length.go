package validator

import "github.com/alumigo/validator/errors"

const LengthName = "Length"

type ComposeLength[Vr Validator[S], S ~[]V | ~string | ~map[K]V | chan V, K comparable, V any] struct {
	Validator Vr
	Length    Validators[int]
}

func NewComposeLength[Vr Validator[S], S ~[]V | ~string | ~map[K]V | chan V, K comparable, V any](
	validator Vr,
	length ...Validator[int],
) *ComposeLength[Vr, S, K, V] {

	result := &ComposeLength[Vr, S, K, V]{
		Validator: validator,
		Length:    length,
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

	return errors.NewValidator(this.Validator, data, err)
}
