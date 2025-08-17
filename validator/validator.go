package validator

import "github.com/aeralia/validator/errors"

type Validator[Result any] interface {
	errors.Named
	Validate(data Result) error
}

type Assertable interface {
	Assert() string
}
