package validator

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCallback(t *testing.T) {

	errSentinel := errors.New("callback error")

	tests := []struct {
		name      string
		validator ValidatorT[string]
		param     string
		error     error
	}{
		{
			name:      "success",
			validator: NewCallback[string]("MyCallback", func(s string) error { return nil }),
			param:     "hello",
			error:     nil,
		},
		{
			name:      "fail",
			validator: NewCallback[string]("MyCallback", func(s string) error { return errSentinel }),
			param:     "hello",
			error:     errSentinel,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.validator.ValidateT(tc.param)
			assert.Equal(t, tc.error, err)
		})
	}
}

func TestCallbackProperty(t *testing.T) {
	v := NewCallback[string]("MyCallback", func(s string) error { return nil })
	assert.Equal(t, "MyCallback", v.Name())
}
