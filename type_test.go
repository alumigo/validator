package validator

import (
	"testing"

	"github.com/alumigo/errors"
	errors2 "github.com/alumigo/validator/errors"
	"github.com/stretchr/testify/assert"
)

type myImpl struct{}

func (m *myImpl) DoSomething() {}

func TestType(t *testing.T) {

	tests := []struct {
		name      string
		validator Validator[any]
		param     any
		error     error
	}{
		{
			name:      "success - value implements specific type",
			validator: NewType[any, *myImpl](),
			param:     &myImpl{},
			error:     nil,
		},
		{
			name:      "fail - value does not implement specific type",
			validator: NewType[any, *myImpl](),
			param:     "not a myImpl",
			error: errors2.NewValidator(
				NewType[any, *myImpl](),
				"not a myImpl",
				errors.NewTypeFromValue((*myImpl)(nil), "not a myImpl"),
			),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.validator.Validate(tc.param)
			assert.Equal(t, tc.error, err)
		})
	}
}

func TestTypeProperty(t *testing.T) {
	v := NewType[any, *myImpl]()
	assert.Equal(t, "Type", v.Name())
}
