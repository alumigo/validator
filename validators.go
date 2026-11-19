package validator

import (
	"github.com/alumigo/errors"
	"github.com/samber/lo"
)

type Validators[Type any] []Validator[Type]

func (this Validators[Type]) Name() string {

	return "ValidatorsT"
}

func (this Validators[Type]) Target() any {

	var target Type
	return target

}

func (this Validators[Type]) Length() int {

	return len(this)
}

func (this *Validators[Type]) AddAny(convertibles ...ValidatorAny) {

	filtered := Filters[Type](convertibles, nil)
	*this = lo.Uniq(append(*this, filtered...))
}

func (this *Validators[Type]) SetAny(convertibles ...ValidatorAny) {

	filtered := Filters[Type](convertibles, nil)
	*this = filtered

}

func (this *Validators[Type]) Add(convertibles ...Validator[Type]) {

	*this = lo.Uniq(append(*this, convertibles...))
}

func (this *Validators[Type]) Set(convertibles ...Validator[Type]) {

	*this = lo.Uniq(convertibles)
}

func (this Validators[Type]) Validators() []ValidatorAny {

	return lo.Map(this, func(item Validator[Type], _ int) ValidatorAny {
		return item
	})
}

func (this Validators[Type]) Validatable(data any) (ok bool) {

	_, ok = data.(Type)
	return
}

func (this Validators[Type]) Validate(value Type) error {

	length := len(this)
	if length == 0 {
		return nil
	}

	errs := make(errors.Errors, 0, length)

	for _, validator := range this {

		err := validator.Validate(value)

		if err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return errs
	}

	return nil
}

func (this Validators[Type]) ValidateAny(value any) error {

	return ValidatorsValidate(this, value)

}
