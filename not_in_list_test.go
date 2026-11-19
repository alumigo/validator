package validator

import (
	"testing"

	"github.com/alumigo/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestNotInListProperty(t *testing.T) {
	assert.Equal(t, "NotInList", NewNotInList([]string{}).Name())
}

func TestNotInList(t *testing.T) {

	tests := []struct {
		name        string
		validator   Validator[string]
		param       any
		validatable bool
		error       error
	}{
		{
			name:        "success - value found in list",
			validator:   NewNotInList([]string{"a", "b", "c"}),
			param:       "d",
			validatable: true,
			error:       nil,
		},
		{
			name:        "success - last value found in list",
			validator:   NewNotInList([]string{"a", "b", "c"}),
			param:       "d",
			validatable: true,
			error:       nil,
		},
		{
			name:        "fail - value not found in list",
			validator:   NewNotInList([]string{"a", "b", "c"}),
			param:       "a",
			validatable: true,
			error:       errors.NewValidator(NewNotInList([]string{"a", "b", "c"}), "a", nil),
		},
		{
			name:        "fail - empty list",
			validator:   NewNotInList([]string{}),
			param:       "x",
			validatable: true,
			error:       nil,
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

			param, ok := tc.param.(string)
			if ok {
				err := tc.validator.Validate(param)
				assert.Equal(t, tc.error, err)
			}
		})
	}
}
