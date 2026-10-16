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

//
//type MapLengthErrorCode string
//
//type MapLength[M ~map[K]V, K comparable, V any] struct {
//	Length ValidatorT[int]
//
//	ComposeMapValidatable[M, K, V]
//	ComposeTargetT[M]
//}
//
//func NewMapLength[M ~map[K]V, K comparable, V any](validator ValidatorT[int]) *MapLength[M, K, V] {
//
//	result := &MapLength[M, K, V]{
//		Length: validator,
//	}
//	result.ComposeValidatorT = result
//
//	return result
//}
//
//func (this *MapLength[M, K, V]) Name() string {
//	return "MapLength"
//}
//
//func (this *MapLength[M, K, V]) ValidateT(data M) (err error) {
//
//	err = this.Length.ValidateT(len(data))
//	if err == nil {
//
//		return nil
//	}
//
//	return NewErrorValidator(
//		this,
//		data,
//		err,
//	)
//
//}
