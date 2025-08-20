package validator

import "github.com/aeralia/validator/errors"

type Validator[Result any] interface {
	Validate(data Result) error
	errors.Named
}

//type Named[Result any] interface {
//	Validator[Result]
//}

type Assertable interface {
	Assert() string
}
