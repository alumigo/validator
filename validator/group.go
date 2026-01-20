package validator

//
//import (
//	validator_error "github.com/aeralia/validator/errors"
//)
//
//type Group[Type any] struct {
//	ValidatorsT func(Type) error
//}
//
//func NewGroup[Type any](validators func(Type) error) *Group[Type] {
//	return &Group[Type]{
//		ValidatorsT: validators,
//	}
//}
//
//func (receiver *Group[Type]) Name() string {
//	return "Group"
//}
//
//func (this *Group[Type]) ValidateT(value Type) error {
//
//	errors := this.ValidatorsT(value)
//	if errors == nil {
//		return nil
//	}
//
//	//validatorErr, ok := errors.(validator_error.Error)
//	//if !ok {
//	//	validatorErr = validator_error.NewValidator(
//	//		validator_error.OptPrevious(errors),
//	//		validator_error.OptValidator(validator_error.NewName("error")),
//	//	).(validator_error.Error)
//	//}
//
//	err := validator_error.NewValidator(
//		this,
//		value,
//		nil,
//		nil,
//	)
//	//err := validator_error.NewValidator(
//	//	validator_error.OptValidator(this),
//	//	validator_error.OptValue(value),
//	//)
//
//	//return validatorErr.Prepend(err)
//	return validator_error.ValidatorsT{err, errors}
//
//}
