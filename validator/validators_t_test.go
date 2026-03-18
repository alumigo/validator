package validator

import (
	"testing"

	aerrors "github.com/aeralia/errors/errors"
	verrors "github.com/aeralia/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestValidatorsT(t *testing.T) {

	v1 := NewNotEmpty[string]()

	tests := []struct {
		name  string
		vt    ValidatorsT[string]
		param string
		error error
	}{
		{
			name:  "success - all validators pass",
			vt:    ValidatorsT[string]{v1},
			param: "hello",
			error: nil,
		},
		{
			name:  "fail - one validator fails",
			vt:    ValidatorsT[string]{v1},
			param: "",
			error: aerrors.Errors{verrors.NewValidator(v1, "", nil, nil)},
		},
		{
			name:  "success - empty ValidatorsT returns nil",
			vt:    ValidatorsT[string]{},
			param: "anything",
			error: nil,
		},
		{
			name:  "fail - multiple validators fail",
			vt:    ValidatorsT[string]{v1, v1},
			param: "",
			error: aerrors.Errors{
				verrors.NewValidator(v1, "", nil, nil),
				verrors.NewValidator(v1, "", nil, nil),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.vt.ValidateT(tc.param)
			assert.Equal(t, tc.error, err)
		})
	}
}

func TestValidatorsTName(t *testing.T) {
	vt := ValidatorsT[string]{}
	assert.Equal(t, "ValidatorsT", vt.Name())
}

func TestValidatorsTLength(t *testing.T) {
	v1 := NewNotEmpty[string]()
	vt := ValidatorsT[string]{v1, v1}
	assert.Equal(t, 2, vt.Length())
}

func TestValidatorsTAddValidators(t *testing.T) {
	v1 := NewNotEmpty[string]()
	vt := ValidatorsT[string]{}
	vt.AddValidators([]Validator{v1})
	assert.Equal(t, 1, vt.Length())
}

func TestValidatorsTSetValidators(t *testing.T) {
	v1 := NewNotEmpty[string]()
	v2 := NewNotEmpty[string]()
	vt := ValidatorsT[string]{v1}
	vt.SetValidators([]Validator{v2})
	assert.Equal(t, 1, vt.Length())
}

func TestValidatorsTAddValidatorsT(t *testing.T) {
	v1 := NewNotEmpty[string]()
	vt := ValidatorsT[string]{}
	vt.AddValidatorsT([]ValidatorT[string]{v1})
	assert.Equal(t, 1, vt.Length())
}

func TestValidatorsTValidatable(t *testing.T) {
	vt := ValidatorsT[string]{}
	assert.True(t, vt.Validatable("hello"))
	assert.False(t, vt.Validatable(42))
}

func TestValidatorsTValidate(t *testing.T) {
	v1 := NewNotEmpty[string]()
	vt := ValidatorsT[string]{v1}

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
			error: aerrors.Errors{verrors.NewValidator(v1, "", nil, nil)},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := vt.Validate(tc.param)
			assert.Equal(t, tc.error, err)
		})
	}
}
