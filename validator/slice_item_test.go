package validator

import (
	"testing"

	"github.com/aeralia/errors/errors"
	verrors "github.com/aeralia/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestSliceItem(t *testing.T) {

	notEmpty := NewNotEmpty[string]()

	tests := []struct {
		name        string
		validator   ValidatorT[[]string]
		param       any
		validatable bool
		error       error
	}{
		{
			name:        "success - all items valid",
			validator:   NewSliceItem[[]string, string](notEmpty),
			param:       []string{"hello", "world"},
			validatable: true,
			error:       nil,
		},
		{
			name:        "success - empty slice",
			validator:   NewSliceItem[[]string, string](notEmpty),
			param:       []string{},
			validatable: true,
			error:       nil,
		},
		{
			name:        "fail - one item invalid",
			validator:   NewSliceItem[[]string, string](notEmpty),
			param:       []string{"hello", ""},
			validatable: true,
			error: errors.Map{
				"1": verrors.NewValidator(notEmpty, "", nil, nil),
			},
		},
		{
			name:        "fail - all items invalid",
			validator:   NewSliceItem[[]string, string](notEmpty),
			param:       []string{"", ""},
			validatable: true,
			error: errors.Map{
				"0": verrors.NewValidator(notEmpty, "", nil, nil),
				"1": verrors.NewValidator(notEmpty, "", nil, nil),
			},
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

			param, ok := tc.param.([]string)
			if ok {
				err := tc.validator.ValidateT(param)
				assert.Equal(t, tc.error, err)
			}
		})
	}
}

func TestSliceItemProperty(t *testing.T) {
	v := NewSliceItem[[]string, string](NewNotEmpty[string]())
	assert.Equal(t, "SliceItem", v.Name())
}
