package validator

type MapLength[M ~map[K]V, K comparable, V any] struct {
	*ComposeLength[*MapLength[M, K, V], M, K, V]

	ComposeMapValidatable[M, K, V]
	ComposeTargetT[M]
}

func NewMapLength[M ~map[K]V, K comparable, V any](validator ValidatorT[int]) *MapLength[M, K, V] {

	result := &MapLength[M, K, V]{}

	result.ComposeMapValidatable.ComposeValidatorT = result
	result.ComposeLength = NewComposeLength[*MapLength[M, K, V], M, K, V](result, validator)
	return result
}
