package validator

type WrapAssertTarget[T any] struct {
	ValidatorAny
}

func NewWrapAssertTarget[T any](
	conversion ValidatorAny,
) (*WrapAssertTarget[T], bool) {

	_, ok := conversion.Target().(T)
	if !ok {

		var val T
		ok = conversion.Validatable(val)
		if !ok {
			return nil, false
		}

	}

	result := &WrapAssertTarget[T]{
		ValidatorAny: conversion,
	}
	return result, true

}

func (this *WrapAssertTarget[T]) Validate(value T) (err error) {

	return this.ValidatorAny.ValidateAny(value)

}
