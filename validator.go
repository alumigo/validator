package validator

type Validator[Result any] interface {
	ComposeValidator[Result]
	ValidatorAny
}

type ComposeValidator[Result any] interface {
	Validate(data Result) error
}

type ValidatorAny interface {
	ValidateAny(data any) error
	Validatable(data any) bool
	Target() any
	Name() string
}

//type Assertable interface {
//	Assert() string
//}
