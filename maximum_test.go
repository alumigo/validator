package validator

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMaximum(t *testing.T) {

	tests := []struct {
		name      string
		validator ValidatorT[int]
		param     int
		error     error
	}{
		{
			name:      "success - value below maximum inclusive",
			validator: NewMaximum[int](10, true),
			param:     9,
			error:     nil,
		},
		{
			name:      "success - value equals maximum inclusive",
			validator: NewMaximum[int](10, true),
			param:     10,
			error:     nil,
		},
		{
			name:      "fail - value exceeds maximum inclusive",
			validator: NewMaximum[int](10, true),
			param:     11,
			error:     NewErrorValidator(NewMaximum[int](10, true), 11, nil),
		},
		{
			name:      "success - value below maximum exclusive",
			validator: NewMaximum[int](10, false),
			param:     9,
			error:     nil,
		},
		{
			name:      "fail - value equals maximum exclusive",
			validator: NewMaximum[int](10, false),
			param:     10,
			error:     NewErrorValidator(NewMaximum[int](10, false), 10, nil),
		},
		{
			name:      "fail - value exceeds maximum exclusive",
			validator: NewMaximum[int](10, false),
			param:     11,
			error:     NewErrorValidator(NewMaximum[int](10, false), 11, nil),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.validator.ValidateT(tc.param)
			assert.Equal(t, tc.error, err)
		})
	}
}

func TestMaximumProperty(t *testing.T) {
	assert.Equal(t, "Maximum", NewMaximum[int](0, false).Name())
}
