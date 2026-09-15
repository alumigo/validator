package validator

import (
	"testing"

	"github.com/alumigo/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestMinimum(t *testing.T) {

	tests := []struct {
		name      string
		validator ValidatorT[int]
		param     int
		error     error
	}{
		{
			name:      "success - value above minimum inclusive",
			validator: NewMinimum[int](5, false),
			param:     6,
			error:     nil,
		},
		{
			name:      "success - value equals minimum inclusive",
			validator: NewMinimum[int](5, false),
			param:     5,
			error:     nil,
		},
		{
			name:      "fail - value below minimum inclusive",
			validator: NewMinimum[int](5, false),
			param:     4,
			error:     errors.NewValidator(NewMinimum[int](5, false), 4, nil, nil),
		},
		{
			name:      "success - value above minimum exclusive",
			validator: NewMinimum[int](5, true),
			param:     6,
			error:     nil,
		},
		{
			name:      "fail - value equals minimum exclusive",
			validator: NewMinimum[int](5, true),
			param:     5,
			error:     errors.NewValidator(NewMinimum[int](5, true), 5, nil, nil),
		},
		{
			name:      "fail - value below minimum exclusive",
			validator: NewMinimum[int](5, true),
			param:     4,
			error:     errors.NewValidator(NewMinimum[int](5, true), 4, nil, nil),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.validator.ValidateT(tc.param)
			assert.Equal(t, tc.error, err)
		})
	}
}

func TestMinimumProperty(t *testing.T) {
	assert.Equal(t, "Minimum", NewMinimum[int](0, false).Name())
}
