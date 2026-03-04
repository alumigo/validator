package validator

type ValidatorT[Result any] interface {
	ComposeValidatorT[Result]
	Validator
}

type ComposeValidatorT[Result any] interface {
	ValidateT(data Result) error
}

type Validator interface {
	Validate(data any) error
	Validatable(data any) bool
	Target() any
}

type Validatorz interface {
	IsTarget(any2 any) bool
}

//type Named[Result any] interface {
//	ValidatorT[Result]
//}

type Assertable interface {
	Assert() string
}
