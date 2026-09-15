package validator

import (
	"testing"

	"github.com/alumigo/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestNotInList(t *testing.T) {

	tests := []struct {
		name        string
		validator   ValidatorT[string]
		param       any
		validatable bool
		error       error
	}{
		{
			name:        "success - value found in list",
			validator:   NewNotInList([]string{"a", "b", "c"}),
			param:       "a",
			validatable: true,
			error:       nil,
		},
		{
			name:        "success - last value found in list",
			validator:   NewNotInList([]string{"a", "b", "c"}),
			param:       "c",
			validatable: true,
			error:       nil,
		},
		{
			name:        "fail - value not found in list",
			validator:   NewNotInList([]string{"a", "b", "c"}),
			param:       "d",
			validatable: true,
			error:       errors.NewValidator(NewNotInList([]string{"a", "b", "c"}), "d", nil, nil),
		},
		{
			name:        "fail - empty list",
			validator:   NewNotInList([]string{}),
			param:       "x",
			validatable: true,
			error:       errors.NewValidator(NewNotInList([]string{}), "x", nil, nil),
		},
	}

	for _, tc := range tests {

		t.Run(tc.name, func(t *testing.T) {

			validatable := tc.validator.Validatable(tc.param)
			assert.Equal(t, tc.validatable, validatable)

			err := tc.validator.Validate(tc.param)
			assert.Equal(t, tc.error, err)

			if !validatable {
				return
			}

			param, ok := tc.param.(string)
			if ok {
				err := tc.validator.ValidateT(param)
				assert.Equal(t, tc.error, err)
			}
		})
	}
}

func TestNotInListProperty(t *testing.T) {
	assert.Equal(t, "NotInList", NewNotInList([]string{}).Name())
}
