package validator

import (
	"fmt"

	"github.com/alumigo/errors"
)

const MapName = "Map"

type Map[M ~map[K]V, K comparable, V any] struct {
	Key   Validator[K]
	Value Validator[V]

	ComposeMapValidatable[M, K, V]
	ComposeTargetT[M]
}

func NewMap[M ~map[K]V, K comparable, V any](
	key Validator[K],
	value Validator[V],

) *Map[M, K, V] {

	result := &Map[M, K, V]{
		Value: value,
		Key:   key,
	}
	result.ComposeValidator = result

	return result
}

func NewMapValue[M ~map[K]V, K comparable, V any](
	value Validator[V],
) *Map[M, K, V] {

	return NewMap[M, K, V](nil, value)
}

func NewMapKey[M ~map[K]V, K comparable, V any](
	key Validator[K],
) *Map[M, K, V] {

	return NewMap[M, K, V](key, nil)
}

func (receiver *Map[M, K, V]) Name() string {

	return MapName
}

func (receiver *Map[M, K, V]) Validate(data M) error {

	results := make(errors.Map, len(data))

	for key, value := range data {

		var Errors errors.Errors

		if receiver.Key != nil {
			err := receiver.Key.Validate(key)
			if err != nil {
				Errors = append(Errors, errors.NewKey(key, err))
			}
		}

		if receiver.Value != nil {
			err := receiver.Value.Validate(value)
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
