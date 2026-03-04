package validator

type WrapAssertTarget[T any] struct {
	Validator
}

func NewWrapAssertTarget[T any](
	conversion Validator,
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
		Validator: conversion,
	}
	return result, true

}

func (this *WrapAssertTarget[T]) ValidateT(value T) (err error) {

	return this.Validator.Validate(value)

}
