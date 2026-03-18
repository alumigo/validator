package validator

import (
	"testing"

	"github.com/aeralia/errors/errors"
	"github.com/stretchr/testify/assert"
)

func TestMapItem(t *testing.T) {

	notEmpty := NewNotEmpty[string]()

	tests := []struct {
		name      string
		validator ValidatorT[map[string]string]
		param     map[string]string
		wantErr   bool
	}{
		{
			name:      "success - all values valid",
			validator: NewMapItem[map[string]string, string, string](notEmpty),
			param:     map[string]string{"a": "hello", "b": "world"},
			wantErr:   false,
		},
		{
			name:      "success - empty map",
			validator: NewMapItem[map[string]string, string, string](notEmpty),
			param:     map[string]string{},
			wantErr:   false,
		},
		{
			name:      "fail - one value invalid",
			validator: NewMapItem[map[string]string, string, string](notEmpty),
			param:     map[string]string{"a": "hello", "b": ""},
			wantErr:   true,
		},
		{
			name:      "fail - all values invalid",
			validator: NewMapItem[map[string]string, string, string](notEmpty),
			param:     map[string]string{"a": "", "b": ""},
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

func TestMapItemProperty(t *testing.T) {
	v := NewMapItem[map[string]string, string, string](NewNotEmpty[string]())
	assert.Equal(t, "MapItem", v.Name())
}
