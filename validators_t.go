package validator

import (
	"github.com/alumigo/errors"
	"github.com/samber/lo"
)

type ValidatorsT[Type any] []Validator[Type]

func (this ValidatorsT[Type]) Name() string {
	return "ValidatorsT"
}

func (this ValidatorsT[Type]) Length() int {

	return len(this)
}

func (this *ValidatorsT[Type]) AddValidators(convertibles []ValidatorAny) {

	filtered := FiltersT[Type](convertibles, nil)
	*this = lo.Uniq(append(*this, filtered...))
}

func (this ValidatorsT[Type]) Validators() []ValidatorAny {

	return lo.Map(this, func(item Validator[Type], _ int) ValidatorAny {
		return item
	})
}

func (this *ValidatorsT[Type]) SetValidators(convertibles []ValidatorAny) {

	filtered := FiltersT[Type](convertibles, nil)
	*this = filtered

}

func (this *ValidatorsT[Type]) AddValidatorsT(convertibles []Validator[Type]) {

	*this = lo.Uniq(append(*this, convertibles...))
}

func (this ValidatorsT[Type]) Validatable(data any) (ok bool) {

	_, ok = data.(Type)
	return
}

func (this ValidatorsT[Type]) Validate(value Type) error {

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

func (this ValidatorsT[Type]) ValidateAny(value any) error {

	return ValidatorsValidate(this, value)

}
