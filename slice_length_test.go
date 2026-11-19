package validator

import (
	"testing"

	errors2 "github.com/alumigo/errors"
	"github.com/alumigo/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestSliceLengthProperty(t *testing.T) {
	v := NewSliceLength[[]string, string](NewMinimum[int](0, false))
	assert.Equal(t, "Length", v.Name())
}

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
			validator:   NewSliceLength[[]string, string](NewMinimum[int](2, true)),
			param:       []string{"a", "b"},
			validatable: true,
			error:       nil,
		},
		{
			name:        "success - length meets minimum, SliceOfString",
			validator:   NewSliceLength[[]string, string](NewMinimum[int](2, true)),
			param:       SliceOfString{"a", "b"},
			validatable: false,
			error:       errors2.NewTypeFromValue([]string{}, SliceOfString{}),
		},
		{
			name:        "success - length exceeds minimum",
			validator:   NewSliceLength[[]string, string](NewMinimum[int](2, true)),
			param:       []string{"a", "b", "c"},
			validatable: true,
			error:       nil,
		},
		{
			name:        "fail - length below minimum",
			validator:   NewSliceLength[[]string, string](NewMinimum[int](2, true)),
			param:       []string{"a"},
			validatable: true,
			error: errors.NewValidator(
				NewSliceLength[[]string, string](NewMinimum[int](2, true)),
				[]string{"a"},
				errors.NewValidator(NewMinimum[int](2, true), 1, nil),
			),
		},
		{
			name:        "success - empty slice with zero minimum",
			validator:   NewSliceLength[[]string, string](NewMinimum[int](0, true)),
			param:       []string{},
			validatable: true,
			error:       nil,
		},
		{
			name:        "fail - invalid type",
			validator:   NewSliceLength[[]string, string](NewMinimum[int](0, true)),
			param:       1,
			validatable: false,
			error:       errors2.NewTypeFromValue([]string{}, 1),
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
				err2 := tc.validator.Validate(param)
				assert.Equal(t, tc.error, err2)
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
			validator:   NewSliceLength[SliceOfString, string](NewMinimum[int](2, true)),
			param:       SliceOfString{"a", "b"},
			validatable: true,
			error:       nil,
		},
		{
			name:        "success - length meets minimum, []string",
			validator:   NewSliceLength[SliceOfString, string](NewMinimum[int](2, true)),
			param:       []string{"a", "b"},
			validatable: true,
			error:       nil,
		},
		{
			name:        "success - length exceeds minimum",
			validator:   NewSliceLength[SliceOfString, string](NewMinimum[int](2, true)),
			param:       SliceOfString{"a", "b", "c"},
			validatable: true,
			error:       nil,
		},
		{
			name:        "fail - length below minimum",
			validator:   NewSliceLength[SliceOfString, string](NewMinimum[int](2, true)),
			param:       SliceOfString{"a"},
			validatable: true,
			error: errors.NewValidator(
				NewSliceLength[SliceOfString, string](NewMinimum[int](2, true)),
				SliceOfString{"a"},
				errors.NewValidator(NewMinimum[int](2, true), 1, nil),
			),
		},
		{
			name:        "success - empty slice with zero minimum",
			validator:   NewSliceLength[SliceOfString, string](NewMinimum[int](0, true)),
			param:       SliceOfString{},
			validatable: true,
			error:       nil,
		},
		{
			name:        "fail - wrong type",
			validator:   NewSliceLength[SliceOfString, string](NewMinimum[int](0, true)),
			param:       1,
			validatable: false,
			error:       errors2.NewTypeFromValue(SliceOfString{}, 1),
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
