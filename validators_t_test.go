package validator

import (
	"testing"

	aerrors "github.com/alumigo/errors"
	"github.com/stretchr/testify/assert"
)

func TestValidatorsCompatibility(t *testing.T) {

	var _ ValidatorAny = Validators[string]{}
	var _ Validator[string] = Validators[string]{}
	var _ ListAny = &Validators[string]{}
	var _ List[string] = &Validators[string]{}
}

func TestValidators(t *testing.T) {

	v1 := NewNotEmpty[string]()

	tests := []struct {
		name  string
		vt    Validators[string]
		param string
		error error
	}{
		{
			name:  "success - all validators pass",
			vt:    Validators[string]{v1},
			param: "hello",
			error: nil,
		},
		{
			name:  "fail - one validator fails",
			vt:    Validators[string]{v1},
			param: "",
			error: aerrors.Errors{NewErrorValidator(v1, "", nil)},
		},
		{
			name:  "success - empty ValidatorsT returns nil",
			vt:    Validators[string]{},
			param: "anything",
			error: nil,
		},
		{
			name:  "fail - multiple validators fail",
			vt:    Validators[string]{v1, v1},
			param: "",
			error: aerrors.Errors{
				NewErrorValidator(v1, "", nil),
				NewErrorValidator(v1, "", nil),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.vt.Validate(tc.param)
			assert.Equal(t, tc.error, err)
		})
	}
}

func TestValidatorsTName(t *testing.T) {
	vt := Validators[string]{}
	assert.Equal(t, "ValidatorsT", vt.Name())
}

func TestValidatorsTLength(t *testing.T) {
	v1 := NewNotEmpty[string]()
	vt := Validators[string]{v1, v1}
	assert.Equal(t, 2, vt.Length())
}

func TestValidatorsTAddValidators(t *testing.T) {
	v1 := NewNotEmpty[string]()
	vt := Validators[string]{}
	vt.AddValidators([]ValidatorAny{v1})
	assert.Equal(t, 1, vt.Length())
}

func TestValidatorsTSetValidators(t *testing.T) {
	v1 := NewNotEmpty[string]()
	v2 := NewNotEmpty[string]()
	vt := Validators[string]{v1}
	vt.SetValidators([]ValidatorAny{v2})
	assert.Equal(t, 1, vt.Length())
}

func TestValidatorsTAddValidatorsT(t *testing.T) {
	v1 := NewNotEmpty[string]()
	vt := Validators[string]{}
	vt.AddValidatorsT([]Validator[string]{v1})
	assert.Equal(t, 1, vt.Length())
}

func TestValidatorsTValidatable(t *testing.T) {
	vt := Validators[string]{}
	assert.True(t, vt.Validatable("hello"))
	assert.False(t, vt.Validatable(42))
}

func TestValidatorsTValidate(t *testing.T) {
	v1 := NewNotEmpty[string]()
	vt := Validators[string]{v1}

	tests := []struct {
		name  string
		param any
		error error
	}{
		{
			name:  "success via Validate",
			param: "hello",
			error: nil,
		},
		{
			name:  "success - wrong type skipped",
			param: 42,
			error: nil,
		},
		{
			name:  "fail - empty string",
			param: "",
			error: aerrors.Errors{NewErrorValidator(v1, "", nil)},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := vt.ValidateAny(tc.param)
			assert.Equal(t, tc.error, err)
		})
	}
}
