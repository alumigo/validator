package validator

const LengthName = "Length"

type ComposeLength[Vr ValidatorT[S], S ~[]V | ~string | ~map[K]V | chan V, K comparable, V any] struct {
	ValidatorT Vr
	Length     ValidatorT[int]
}

func NewComposeLength[Vr ValidatorT[S], S ~[]V | ~string | ~map[K]V | chan V, K comparable, V any](
	validator Vr,
	length ValidatorT[int],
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

func (this *ComposeLength[Vr, S, K, V]) ValidateT(data S) (err error) {

	err = this.Length.ValidateT(len(data))
	if err == nil {
		return nil
	}

	return NewErrorValidator[Vr](this.ValidatorT, data, err)
}
