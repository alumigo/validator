package validator

type MapLength[M ~map[K]V, K comparable, V any] struct {
	*ComposeLength[*MapLength[M, K, V], M, K, V]

	ComposeMapValidatable[M, K, V]
	ComposeTarget[M]
}

func NewMapLength[M ~map[K]V, K comparable, V any](validator ...Validator[int]) *MapLength[M, K, V] {

	result := &MapLength[M, K, V]{}

	result.ComposeMapValidatable.ComposeValidator = result
	result.ComposeLength = NewComposeLength[*MapLength[M, K, V], M, K, V](result, validator...)
	return result
}
