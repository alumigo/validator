package validator

import (
	"testing"

	"github.com/aeralia/validator/errors"
	"github.com/stretchr/testify/assert"
)

func TestSliceLength(t *testing.T) {

	tests := []struct {
		name      string
		validator *SliceLength[[]string, string]
		param     []string
		wantErr   bool
	}{
		{
			name:      "success - length meets minimum",
			validator: NewSliceLength[[]string, string](NewMinimum[int](2, false)),
			param:     []string{"a", "b"},
			wantErr:   false,
		},
		{
			name:      "success - length exceeds minimum",
			validator: NewSliceLength[[]string, string](NewMinimum[int](2, false)),
			param:     []string{"a", "b", "c"},
			wantErr:   false,
		},
		{
			name:      "fail - length below minimum",
			validator: NewSliceLength[[]string, string](NewMinimum[int](2, false)),
			param:     []string{"a"},
			wantErr:   true,
		},
		{
			name:      "success - empty slice with zero minimum",
			validator: NewSliceLength[[]string, string](NewMinimum[int](0, false)),
			param:     []string{},
			wantErr:   false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.validator.ValidateT(tc.param)
			if tc.wantErr {
				validatorErr, ok := err.(*errors.Validator)
				assert.True(t, ok)
				assert.NotNil(t, validatorErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestSliceLengthProperty(t *testing.T) {
	v := NewSliceLength[[]string, string](NewMinimum[int](0, false))
	assert.Equal(t, "SliceLength", v.Name())
}
