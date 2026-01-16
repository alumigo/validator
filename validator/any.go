package validator

//
//import (
//	validator_error "github.com/aeralia/validator/errors"
//)
//
//type Any[Type any] struct {
//	Expected  Type
//	Validator ValidatorT[Type]
//}
//
//func NewAny[Type any](
//	validator ValidatorT[Type],
//) *Any[Type] {
//	return &Any[Type]{
//		Validator: validator,
//	}
//}
//
//func (this *Any[Type]) Name() string {
//
//	return this.Validator.Name()
//}
//
//func (this *Any[Type]) Unwrap() any {
//
//	return this.Validator
//}
//
//func (this *Any[Type]) ValidateT(value any) error {
//
//	asserted, ok := value.(Type)
//	if ok {
//		return this.Validator.ValidateT(asserted)
//	}
//
//	return &validator_error.Validator{
//		Validator: this,
//		Value:     value,
//	}
//
//	//return& validator_error.ValidatorT(
//	//	//validator_error.OptCode(validator_error.CodeType),
//	//	validator_error.OptValidator(this),
//	//	validator_error.OptValue(value),
//	//)
//
//}
