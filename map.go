package validator

import (
	"fmt"

	"github.com/alumigo/errors"
)

const MapName = "Map"

type Map[M ~map[K]V, K comparable, V any] struct {
	Key   ValidatorT[K]
	Value ValidatorT[V]

	ComposeMapValidatable[M, K, V]
	ComposeTargetT[M]
}

func NewMap[M ~map[K]V, K comparable, V any](
	key ValidatorT[K],
	value ValidatorT[V],

) *Map[M, K, V] {

	result := &Map[M, K, V]{
		Value: value,
		Key:   key,
	}
	result.ComposeValidatorT = result

	return result
}

func NewMapValue[M ~map[K]V, K comparable, V any](
	value ValidatorT[V],
) *Map[M, K, V] {

	return NewMap[M, K, V](nil, value)
}

func NewMapKey[M ~map[K]V, K comparable, V any](
	key ValidatorT[K],
) *Map[M, K, V] {

	return NewMap[M, K, V](key, nil)
}

func (receiver *Map[M, K, V]) Name() string {

	return MapName
}

func (receiver *Map[M, K, V]) ValidateT(data M) error {

	results := make(errors.Map, len(data))

	for key, value := range data {

		var Errors errors.Errors

		if receiver.Key != nil {
			err := receiver.Key.ValidateT(key)
			if err != nil {
				Errors = append(Errors, errors.NewKey(key, err))
			}
		}

		if receiver.Value != nil {
			err := receiver.Value.ValidateT(value)
			if err != nil {
				Errors = append(Errors, errors.NewValue(value, err))
			}
		}

		switch len(Errors) {
		case 1:
			results[fmt.Sprint(key)] = Errors[0]
		case 2:
			results[fmt.Sprint(key)] = Errors
		}

	}

	if len(results) > 0 {

		return results
	}

	return nil

}
