package validator

import (
	"testing"

	aerrors "github.com/aeralia/errors/errors"
	"github.com/stretchr/testify/assert"
)

func TestValidators(t *testing.T) {

	v1 := NewNotEmpty[string]()
	v2 := NewMinimum[int](0, false)

	t.Run("success - matching validator passes", func(t *testing.T) {
		vs := Validators{v1}
		err := vs.Validate("hello")
		assert.NoError(t, err)
	})

	t.Run("fail - matching validator fails", func(t *testing.T) {
		vs := Validators{v1}
		err := vs.Validate("")
		assert.Error(t, err)
		errs, ok := err.(aerrors.Errors)
		assert.True(t, ok)
		assert.Len(t, errs, 1)
	})

	t.Run("success - non-matching type is skipped", func(t *testing.T) {
		vs := Validators{v1}
		err := vs.Validate(42) // int is not validatable by NotEmpty[string]
		assert.NoError(t, err)
	})

	t.Run("success - multiple validators all pass", func(t *testing.T) {
		vs := Validators{v1, v2}
		err := vs.Validate("hello") // only v1 matches string
		assert.NoError(t, err)
	})

	t.Run("success - empty Validators returns nil", func(t *testing.T) {
		vs := Validators{}
		err := vs.Validate("anything")
		assert.NoError(t, err)
	})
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
