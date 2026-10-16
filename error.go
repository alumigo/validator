package validator

import "github.com/alumigo/errors"

type Error interface {
	errors.Unwrappable
	//Previous() error
	Value() any
	Validator() Validator
}
