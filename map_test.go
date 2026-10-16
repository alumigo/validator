package validator

import (
	"testing"

	"github.com/alumigo/errors"
	"github.com/stretchr/testify/assert"
)

func TestMapProperty(t *testing.T) {
	v := NewMap[map[string]string, string, string](
		NewNotEmpty[string](),
		NewNotEmpty[string](),
	)
	assert.Equal(t, "Map", v.Name())
}

func TestMapValue(t *testing.T) {

	notEmpty := NewNotEmpty[string]()

	tests := []struct {
		name      string
		validator ValidatorT[map[string]string]
		param     map[string]string
		error     error
	}{
		{
			name:      "success - all values valid",
			validator: NewMapValue[map[string]string, string, string](notEmpty),
			param:     map[string]string{"a": "hello", "b": "world"},
			error:     nil,
		},
		{
			name:      "success - empty map",
			validator: NewMapValue[map[string]string, string, string](notEmpty),
			param:     map[string]string{},
			error:     nil,
		},
		{
			name:      "fail - one value invalid",
			validator: NewMapValue[map[string]string, string, string](notEmpty),
			param:     map[string]string{"a": "hello", "b": ""},
			error: errors.Map{
				"b": errors.NewValue("", NewErrorValidator(notEmpty, "", nil)),
			},
		},
		{
			name:      "fail - all values invalid",
			validator: NewMapValue[map[string]string, string, string](notEmpty),
			param:     map[string]string{"a": "", "b": ""},
			error: errors.Map{
				"a": errors.NewValue("", NewErrorValidator(notEmpty, "", nil)),
				"b": errors.NewValue("", NewErrorValidator(notEmpty, "", nil)),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.validator.ValidateT(tc.param)
			assert.EqualValues(t, tc.error, err)
		})
	}
}

func TestMapKey(t *testing.T) {

	notEmpty := NewNotEmpty[string]()

	tests := []struct {
		name      string
		validator ValidatorT[map[string]int]
		param     map[string]int
		error     error
	}{
		{
			name:      "success - all keys valid",
			validator: NewMapKey[map[string]int, string, int](notEmpty),
			param:     map[string]int{"a": 1, "b": 2},
			error:     nil,
		},
		{
			name:      "success - empty map",
			validator: NewMapKey[map[string]int, string, int](notEmpty),
			param:     map[string]int{},
			error:     nil,
		},
		{
			name:      "fail - one key invalid (empty string key)",
			validator: NewMapKey[map[string]int, string, int](notEmpty),
			param:     map[string]int{"a": 1, "": 2},
			error: errors.Map{
				"": errors.NewKey("", NewErrorValidator(notEmpty, "", nil)),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.validator.ValidateT(tc.param)
			assert.EqualValues(t, tc.error, err)
		})
	}
}

func TestMap(t *testing.T) {

	notEmpty := NewNotEmpty[string]()

	tests := []struct {
		name      string
		validator ValidatorT[map[string]int]
		param     map[string]int
		error     error
	}{
		{
			name:      "success - all keys valid",
			validator: NewMapKey[map[string]int, string, int](notEmpty),
			param:     map[string]int{"a": 1, "b": 2},
			error:     nil,
		},
		{
			name:      "success - empty map",
			validator: NewMapKey[map[string]int, string, int](notEmpty),
			param:     map[string]int{},
			error:     nil,
		},
		{
			name:      "fail - one key invalid (empty string key)",
			validator: NewMapKey[map[string]int, string, int](notEmpty),
			param:     map[string]int{"a": 1, "": 2},
			error: errors.Map{
				"": errors.NewKey("", NewErrorValidator(notEmpty, "", nil)),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.validator.ValidateT(tc.param)
			assert.EqualValues(t, tc.error, err)
		})
	}
}

//func Test(t *testing.T) {
//
//	notEmpty := NewNotEmpty[string]()
//
//	tests := []struct {
//		name      string
//		validator ValidatorT[map[string]string]
//		param     map[string]string
//		error     error
//	}{
//		{
//			name:      "success - all keys valid",
//			validator: NewMap[map[string]string, string, string](notEmpty, notEmpty),
//			param:     map[string]string{"a": "1", "b": "2"},
//			error:     nil,
//		},
//		{
//			name:      "success - empty map",
//			validator: NewMap[map[string]string, string, string](notEmpty, notEmpty),
//			param:     map[string]string{},
//			error:     nil,
//		},
//		{
//			name:      "fail - one key invalid (empty string key)",
//			validator: NewMap[map[string]string, string, string](notEmpty, notEmpty),
//			param:     map[string]string{"a": "1", "": ""},
//			error: errors.Map{
//				"": errors.Errors{
//					errors.NewKey("", NewErrorValidator(notEmpty, "", nil)),
//					errors.NewValue("", NewErrorValidator(notEmpty, "", nil)),
//				},
//			},
//		},
//	}
//
//	for _, tc := range tests {
//		t.Run(tc.name, func(t *testing.T) {
//			err := tc.validator.ValidateT(tc.param)
//			assert.EqualValues(t, tc.error, err)
//		})
//	}
//}
