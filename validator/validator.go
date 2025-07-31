package validator

type Base interface {
	Name() string
}
type Validator[Result any] interface {
	Base
	Validate(data Result) error
}

type Assertable interface {
	Assert() string
}
