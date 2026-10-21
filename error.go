package validator

import "github.com/alumigo/errors"

type Error interface {
	errors.Unwrappable
	Value() any
	Validator() ValidatorAny
}
