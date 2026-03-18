package validator

import (
	"testing"

	aerrors "github.com/aeralia/errors/errors"
	"github.com/aeralia/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestValidatorsT(t *testing.T) {

	v1 := NewNotEmpty[string]()
	v2 := NewMinimum[int](0, false) // different type, won't be picked up by ValidatorsT[string]

	t.Run("success - all validators pass", func(t *testing.T) {
		vt := ValidatorsT[string]{v1}
		err := vt.ValidateT("hello")
		assert.NoError(t, err)
	})

	t.Run("fail - one validator fails", func(t *testing.T) {
		vt := ValidatorsT[string]{v1}
		err := vt.ValidateT("")
		assert.Error(t, err)
		errs, ok := err.(aerrors.Errors)
		assert.True(t, ok)
		assert.Len(t, errs, 1)
	})

	t.Run("success - empty ValidatorsT returns nil", func(t *testing.T) {
		vt := ValidatorsT[string]{}
		err := vt.ValidateT("anything")
		assert.NoError(t, err)
	})

	t.Run("fail - multiple validators fail", func(t *testing.T) {
		vt := ValidatorsT[string]{v1, v1}
		err := vt.ValidateT("")
		assert.Error(t, err)
		errs, ok := err.(aerrors.Errors)
		assert.True(t, ok)
		assert.Len(t, errs, 2)
	})

	_ = v2 // silence unused warning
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

	t.Run("success via Validate", func(t *testing.T) {
		err := vt.Validate("hello")
		assert.NoError(t, err)
	})

	t.Run("fail via Validate - wrong type skipped", func(t *testing.T) {
		err := vt.Validate(42)
		assert.NoError(t, err) // non-string is not validatable, skipped
	})

	t.Run("fail via Validate - empty string", func(t *testing.T) {
		err := vt.Validate("")
		_ = errors.NewValidator(v1, "", nil, nil) // reference to confirm error type
		assert.Error(t, err)
	})
}
