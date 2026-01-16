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
}

//type Named[Result any] interface {
//	ValidatorT[Result]
//}

type Assertable interface {
	Assert() string
}
