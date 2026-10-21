package validator

import (
	"testing"

	aerrors "github.com/alumigo/errors"
	"github.com/stretchr/testify/assert"
)

func TestValidatorsAnyCompatibility(t *testing.T) {

	var _ ValidatorAny = ValidatorsAny{}
	var _ ListAny = &ValidatorsAny{}
}

func TestValidatorsAny(t *testing.T) {

	v1 := NewNotEmpty[string]()
	v2 := NewMinimum[int](0, false)

	tests := []struct {
		name  string
		vs    ValidatorsAny
		param any
		error error
	}{
		{
			name:  "success - matching validator passes",
			vs:    ValidatorsAny{v1},
			param: "hello",
			error: nil,
		},
		{
			name:  "fail - matching validator fails",
			vs:    ValidatorsAny{v1},
			param: "",
			error: aerrors.Errors{NewErrorValidator(v1, "", nil)},
		},
		{
			name:  "success - non-matching type is skipped",
			vs:    ValidatorsAny{v1},
			param: 42,
			error: nil,
		},
		{
			name:  "success - multiple validators all pass",
			vs:    ValidatorsAny{v1, v2},
			param: "hello",
			error: nil,
		},
		{
			name:  "success - empty Validators returns nil",
			vs:    ValidatorsAny{},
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
	vs := ValidatorsAny{}
	assert.Equal(t, "Validators", vs.Name())
}

func TestValidatorsLength(t *testing.T) {
	v1 := NewNotEmpty[string]()
	vs := ValidatorsAny{v1}
	assert.Equal(t, 1, vs.Length())
}

func TestValidatorsAddValidators(t *testing.T) {
	v1 := NewNotEmpty[string]()
	vs := ValidatorsAny{}
	vs.AddValidators([]ValidatorAny{v1})
	assert.Equal(t, 1, vs.Length())
}

func TestValidatorsSetValidators(t *testing.T) {
	v1 := NewNotEmpty[string]()
	v2 := NewNotEmpty[int]()
	vs := ValidatorsAny{v1}
	vs.SetValidators([]ValidatorAny{v2})
	assert.Equal(t, 1, vs.Length())
}

func TestValidatorsValidatable(t *testing.T) {
	v1 := NewNotEmpty[string]()
	vs := ValidatorsAny{v1}
	assert.True(t, vs.Validatable("hello"))
	assert.False(t, vs.Validatable(42))
}
