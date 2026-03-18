package validator

import (
	"testing"

	aerrors "github.com/aeralia/errors/errors"
	verrors "github.com/aeralia/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestValidators(t *testing.T) {

	v1 := NewNotEmpty[string]()
	v2 := NewMinimum[int](0, false)

	tests := []struct {
		name  string
		vs    Validators
		param any
		error error
	}{
		{
			name:  "success - matching validator passes",
			vs:    Validators{v1},
			param: "hello",
			error: nil,
		},
		{
			name:  "fail - matching validator fails",
			vs:    Validators{v1},
			param: "",
			error: aerrors.Errors{verrors.NewValidator(v1, "", nil, nil)},
		},
		{
			name:  "success - non-matching type is skipped",
			vs:    Validators{v1},
			param: 42,
			error: nil,
		},
		{
			name:  "success - multiple validators all pass",
			vs:    Validators{v1, v2},
			param: "hello",
			error: nil,
		},
		{
			name:  "success - empty Validators returns nil",
			vs:    Validators{},
			param: "anything",
			error: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.vs.Validate(tc.param)
			assert.Equal(t, tc.error, err)
		})
	}
}

func TestValidatorsName(t *testing.T) {
	vs := Validators{}
	assert.Equal(t, "Validators", vs.Name())
}

func TestValidatorsLength(t *testing.T) {
	v1 := NewNotEmpty[string]()
	vs := Validators{v1}
	assert.Equal(t, 1, vs.Length())
}

func TestValidatorsAddValidators(t *testing.T) {
	v1 := NewNotEmpty[string]()
	vs := Validators{}
	vs.AddValidators([]Validator{v1})
	assert.Equal(t, 1, vs.Length())
}

func TestValidatorsSetValidators(t *testing.T) {
	v1 := NewNotEmpty[string]()
	v2 := NewNotEmpty[int]()
	vs := Validators{v1}
	vs.SetValidators([]Validator{v2})
	assert.Equal(t, 1, vs.Length())
}

func TestValidatorsValidatable(t *testing.T) {
	v1 := NewNotEmpty[string]()
	vs := Validators{v1}
	assert.True(t, vs.Validatable("hello"))
	assert.False(t, vs.Validatable(42))
}
