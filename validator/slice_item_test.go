package validator

import (
	"testing"

	"github.com/aeralia/errors/errors"
	"github.com/stretchr/testify/assert"
)

func TestSliceItem(t *testing.T) {

	notEmpty := NewNotEmpty[string]()

	tests := []struct {
		name      string
		validator ValidatorT[[]string]
		param     []string
		wantErr   bool
	}{
		{
			name:      "success - all items valid",
			validator: NewSliceItem[[]string, string](notEmpty),
			param:     []string{"hello", "world"},
			wantErr:   false,
		},
		{
			name:      "success - empty slice",
			validator: NewSliceItem[[]string, string](notEmpty),
			param:     []string{},
			wantErr:   false,
		},
		{
			name:      "fail - one item invalid",
			validator: NewSliceItem[[]string, string](notEmpty),
			param:     []string{"hello", ""},
			wantErr:   true,
		},
		{
			name:      "fail - all items invalid",
			validator: NewSliceItem[[]string, string](notEmpty),
			param:     []string{"", ""},
			wantErr:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.validator.ValidateT(tc.param)
			if tc.wantErr {
				errMap, ok := err.(errors.Map)
				assert.True(t, ok)
				assert.NotEmpty(t, errMap)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestSliceItemProperty(t *testing.T) {
	v := NewSliceItem[[]string, string](NewNotEmpty[string]())
	assert.Equal(t, "SliceItem", v.Name())
}
