package validator

type Validator[Result any] interface {
	ComposeValidator[Result]
	ValidatorAny
}

type ComposeValidator[Result any] interface {
	Validate(data Result) error
}

type ValidatorAny interface {
	ComposeValidatorAny
	Target() any
	Name() string
}

type ComposeValidatorAny interface {
	ValidateAny(data any) error
	Validatable(data any) bool
}

type ListAny interface {
	ComposeValidatorAny
	AddAny(convertibles ...ValidatorAny)
	SetAny(convertibles ...ValidatorAny)
}

type List[S any] interface {
	ComposeValidatorAny
	ComposeValidator[S]
	Add(convertibles ...Validator[S])
	Set(convertibles ...Validator[S])
}
