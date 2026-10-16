package validator

//
//import (
//	"fmt"
//
//	"github.com/alumigo/errors"
//)
//
//type MapItem[M ~map[K]V, K comparable, V any] struct {
//	Value ValidatorT[V]
//
//	ComposeMapValidatable[M, K, V]
//	ComposeTargetT[M]
//}
//
//func NewMapItem[M ~map[K]V, K comparable, V any](validator ValidatorT[V]) *MapItem[M, K, V] {
//
//	result := &MapItem[M, K, V]{
//		Value: validator,
//	}
//	result.ComposeValidatorT = result
//
//	return result
//}
//
//func (receiver *MapItem[M, K, V]) Name() string {
//
//	return "MapItem"
//}
//
//func (receiver *MapItem[M, K, V]) ValidateT(data M) error {
//
//	errs := make(errors.Map, len(data))
//
//	for i, element := range data {
//
//		e := receiver.Value.ValidateT(element)
//		if e == nil {
//			continue
//		}
//
//		errs[fmt.Sprint(i)] = e
//	}
//
//	if len(errs) > 0 {
//
//		return errs
//	}
//
//	return nil
//
//}
