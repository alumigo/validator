package validator

import (
	"testing"

	errors2 "github.com/aeralia/errors/errors"
	"github.com/aeralia/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestSliceLength(t *testing.T) {

	type SliceOfString []string

	tests := []struct {
		name        string
		validator   *SliceLength[[]string, string]
		validatable bool
		param       any
		error       error
	}{
		{
			name:        "success - length meets minimum",
			validator:   NewSliceLength[[]string, string](NewMinimum[int](2, false)),
			param:       []string{"a", "b"},
			validatable: true,
			error:       nil,
		},
		{
			name:        "success - length meets minimum, SliceOfString",
			validator:   NewSliceLength[[]string, string](NewMinimum[int](2, false)),
			param:       SliceOfString{"a", "b"},
			validatable: false,
			error:       errors2.NewTypeFromValue([]string{}, SliceOfString{}, nil),
		},
		{
			name:        "success - length exceeds minimum",
			validator:   NewSliceLength[[]string, string](NewMinimum[int](2, false)),
			param:       []string{"a", "b", "c"},
			validatable: true,
			error:       nil,
		},
		{
			name:        "fail - length below minimum",
			validator:   NewSliceLength[[]string, string](NewMinimum[int](2, false)),
			param:       []string{"a"},
			validatable: true,
			error: errors.NewValidator(
				NewSliceLength[[]string, string](NewMinimum[int](2, false)),
				[]string{"a"},
				nil,
				errors.NewValidator(NewMinimum[int](2, false), 1, nil, nil),
			),
		},
		{
			name:        "success - empty slice with zero minimum",
			validator:   NewSliceLength[[]string, string](NewMinimum[int](0, false)),
			param:       []string{},
			validatable: true,
			error:       nil,
		},
		{
			name:        "fail - invalid type",
			validator:   NewSliceLength[[]string, string](NewMinimum[int](0, false)),
			param:       1,
			validatable: false,
			error:       errors2.NewTypeFromValue([]string{}, 1, nil),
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

func TestSliceLengthSpecific(t *testing.T) {

	type SliceOfString []string

	tests := []struct {
		name        string
		validator   *SliceLength[SliceOfString, string]
		validatable bool
		param       any
		error       error
	}{
		{
			name:        "success - length meets minimum",
			validator:   NewSliceLength[SliceOfString, string](NewMinimum[int](2, false)),
			param:       SliceOfString{"a", "b"},
			validatable: true,
			error:       nil,
		},
		{
			name:        "success - length meets minimum, []string",
			validator:   NewSliceLength[SliceOfString, string](NewMinimum[int](2, false)),
			param:       []string{"a", "b"},
			validatable: true,
			error:       nil,
		},
		{
			name:        "success - length exceeds minimum",
			validator:   NewSliceLength[SliceOfString, string](NewMinimum[int](2, false)),
			param:       SliceOfString{"a", "b", "c"},
			validatable: true,
			error:       nil,
		},
		{
			name:        "fail - length below minimum",
			validator:   NewSliceLength[SliceOfString, string](NewMinimum[int](2, false)),
			param:       SliceOfString{"a"},
			validatable: true,
			error: errors.NewValidator(
				NewSliceLength[SliceOfString, string](NewMinimum[int](2, false)),
				SliceOfString{"a"},
				nil,
				errors.NewValidator(NewMinimum[int](2, false), 1, nil, nil),
			),
		},
		{
			name:        "success - empty slice with zero minimum",
			validator:   NewSliceLength[SliceOfString, string](NewMinimum[int](0, false)),
			param:       SliceOfString{},
			validatable: true,
			error:       nil,
		},
		{
			name:        "fail - wrong type",
			validator:   NewSliceLength[SliceOfString, string](NewMinimum[int](0, false)),
			param:       1,
			validatable: false,
			error:       errors2.NewTypeFromValue(SliceOfString{}, 1, nil),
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

func TestSliceLengthProperty(t *testing.T) {
	v := NewSliceLength[[]string, string](NewMinimum[int](0, false))
	assert.Equal(t, "SliceLength", v.Name())
}
