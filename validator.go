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

type ListAny interface {
	ValidatorAny
	AddAny(convertibles ...ValidatorAny)
	SetAny(convertibles ...ValidatorAny)
}

type List[S any] interface {
	ListAny
	Validator[S]
	Add(convertibles ...Validator[S])
	Set(convertibles ...Validator[S])
}

//type Assertable interface {
//	Assert() string
//}
