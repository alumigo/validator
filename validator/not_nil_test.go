package validator

import (
	"testing"

	errors2 "github.com/aeralia/errors/errors"
	"github.com/aeralia/validator/errors"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestNotNil(t *testing.T) {

	tests := []struct {
		name        string
		validator   *NotNil[string]
		param       any
		validatable bool
		error       error
	}{
		{
			name:        "success - non-nil pointer",
			validator:   NewNotNil[string](),
			param:       lo.ToPtr("hello"),
			validatable: true,
			error:       nil,
		},
		{
			name:        "fail - nil pointer",
			validator:   NewNotNil[string](),
			param:       nil,
			validatable: true,
			error:       errors.NewValidator(NewNotNil[string](), (*string)(nil), nil, nil),
		},
		{
			name: "success - non-nil pointer with validation",
			validator: NewNotNilWithValue[string](
				NewStringsLength(NewMinimum[int](3, false)),
			),
			param:       lo.ToPtr("hello"),
			validatable: true,
			error:       nil,
		},
		{
			name: "fail - non-nil pointer with invalid validation",
			validator: NewNotNilWithValue[string](
				NewStringsLength(NewMinimum[int](3, false)),
			),
			param:       lo.ToPtr("ab"),
			validatable: true,
			error: errors.NewValidator(
				NewStringsLength(
					NewMinimum[int](3, false)),
				"ab",
				nil,
				errors.NewValidator(NewMinimum[int](3, false), 2, nil, nil),
			),
		},
		{
			name: "fail - non-nil pointer with validation",
			validator: NewNotNilWithValue[string](
				NewStringsLength(NewMinimum[int](3, false)),
			),
			param:       nil,
			validatable: true,
			error: errors.NewValidator(
				NewNotNilWithValue[string](
					NewStringsLength(NewMinimum[int](3, false)),
				),
				(*string)(nil),
				nil,
				nil,
			),
		},
		{
			name:        "fail - invalid type",
			validator:   NewNotNil[string](),
			param:       1,
			validatable: false,
			error:       errors2.NewTypeFromValue((*string)(nil), 1, nil),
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

			param, ok := tc.param.(*string)
			if ok {
				err := tc.validator.ValidateT(param)
				assert.Equal(t, tc.error, err)
			}

		})
	}
}

func TestNotNilProperty(t *testing.T) {
	assert.Equal(t, "NotNil", NewNotNil[string]().Name())
}
