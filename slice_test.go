package validator

import (
	"testing"

	"github.com/alumigo/errors"
	errors2 "github.com/alumigo/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestSliceItemProperty(t *testing.T) {
	v := NewSlice[[]string, string](NewNotEmpty[string]())
	assert.Equal(t, "Slice", v.Name())
}

func TestSliceItem(t *testing.T) {

	notEmpty := NewNotEmpty[string]()

	tests := []struct {
		name        string
		validator   Validator[[]string]
		param       any
		validatable bool
		error       error
	}{
		{
			name:        "success - all items valid",
			validator:   NewSlice[[]string, string](notEmpty),
			param:       []string{"hello", "world"},
			validatable: true,
			error:       nil,
		},
		{
			name:        "success - empty slice",
			validator:   NewSlice[[]string, string](notEmpty),
			param:       []string{},
			validatable: true,
			error:       nil,
		},
		{
			name:        "fail - one item invalid",
			validator:   NewSlice[[]string, string](notEmpty),
			param:       []string{"hello", ""},
			validatable: true,
			error: errors.Map{
				"1": errors2.NewValidator(notEmpty, "", nil),
			},
		},
		{
			name:        "fail - all items invalid",
			validator:   NewSlice[[]string, string](notEmpty),
			param:       []string{"", ""},
			validatable: true,
			error: errors.Map{
				"0": errors2.NewValidator(notEmpty, "", nil),
				"1": errors2.NewValidator(notEmpty, "", nil),
			},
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

			param, ok := tc.param.([]string)
			if ok {
				err := tc.validator.Validate(param)
				assert.Equal(t, tc.error, err)
			}
		})
	}
}
