package validator

import "github.com/gookit/goutil/arrutil"

func FiltersT[Type any](
	validators []Validator,
	extra func(Validator) (ValidatorT[Type], bool),
) []ValidatorT[Type] {

	return arrutil.Map(validators, func(input Validator) (asserted ValidatorT[Type], ok bool) {

		asserted, ok = input.(ValidatorT[Type])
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
