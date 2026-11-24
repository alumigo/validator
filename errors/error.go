package errors

// ValidatorAny Copy of interface from validator
// work around for cyclic dependency
type ValidatorAny interface {
	ValidateAny(data any) error
	Validatable(data any) bool
	Target() any
	Name() string
}
