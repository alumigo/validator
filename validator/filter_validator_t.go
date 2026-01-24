package validator

import "github.com/gookit/goutil/arrutil"

func FilterValidators[Type any](validators []Validator) []ValidatorT[Type] {

	return arrutil.Map(validators, func(input Validator) (ValidatorT[Type], bool) {
		asserted, ok := input.(ValidatorT[Type])
		if !ok {

			// handle interface against concrete type
			_, ok = input.Target().(Type)
			if ok {
				asserted, ok = NewWrapAssertTarget[Type](input)
			}
		}

		return asserted, ok
	})

}
