package validator

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNilableCompatibility(t *testing.T) {

	var _ Validator[*int] = NewNilable[int](NewMinimum(0, false))
}

func TestNilable(t *testing.T) {

	tests := []struct {
		name        string
		validator   *Nilable[int]
		param       any
		validatable bool
		error       error
	}{

		{
			name:        "fail - invalid type",
			validator:   NewNilable[int](NewMinimum(0, false)),
			param:       new(1),
			validatable: true,
			//error:       errors2.NewTypeFromValue((*string)(nil), 1),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {

			validatable := tc.validator.Validatable(tc.param)
			assert.Equal(t, tc.validatable, validatable)

			err := tc.validator.ValidateAny(tc.param)
			assert.Equal(t, tc.error, err)

			if !validatable {
				return
			}

			param, ok := tc.param.(*int)
			if ok {
				err = tc.validator.Validate(param)
				assert.Equal(t, tc.error, err)
			}

		})
	}
}

func TestNilableProperty(t *testing.T) {
	assert.Equal(t, "Nilable", NewNilable[int](NewMinimum(0, false)).Name())
}
