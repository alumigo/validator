package validator

import "github.com/gookit/goutil/arrutil"

func FiltersT[Type any](
	validators []ValidatorAny,
	extra func(ValidatorAny) (Validator[Type], bool),
) []Validator[Type] {

	return arrutil.Map(validators, func(input ValidatorAny) (asserted Validator[Type], ok bool) {

		asserted, ok = input.(Validator[Type])
		if ok {
			return
		}
		asserted, ok = NewWrapAssertTarget[Type](input)
		if ok {
			return
		}

		if extra != nil {
			return extra(input)
		}

		return
	})

}
