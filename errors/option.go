package errors

type Option func(*Std)

func OptValue(value any) Option {
	return func(receiver *Std) {
		receiver.Value = value
	}
}

func OptCode(code Code) Option {
	return func(receiver *Std) {
		receiver.Code = code
	}
}

func OptExpect(expect any) Option {
	return func(receiver *Std) {
		receiver.Expect = expect
	}
}

func OptKey(key ...string) Option {
	return func(receiver *Std) {
		receiver.Keys = key
	}
}

func OptValidator(validator any) Option {
	return func(receiver *Std) {
		receiver.Validator = validator
	}
}

func OptPrevious(previous error) Option {

	return func(receiver *Std) {
		receiver.Previous = previous
	}
}
