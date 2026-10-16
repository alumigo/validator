package validator

//
//import (
//	"testing"
//
//	"github.com/alumigo/errors"
//	"github.com/stretchr/testify/assert"
//)
//
//func TestMapKey(t *testing.T) {
//
//	notEmpty := NewNotEmpty[string]()
//
//	tests := []struct {
//		name      string
//		validator ValidatorT[map[string]int]
//		param     map[string]int
//		error     error
//	}{
//		{
//			name:      "success - all keys valid",
//			validator: NewMapKey[map[string]int, string, int](notEmpty),
//			param:     map[string]int{"a": 1, "b": 2},
//			error:     nil,
//		},
//		{
//			name:      "success - empty map",
//			validator: NewMapKey[map[string]int, string, int](notEmpty),
//			param:     map[string]int{},
//			error:     nil,
//		},
//		{
//			name:      "fail - one key invalid (empty string key)",
//			validator: NewMapKey[map[string]int, string, int](notEmpty),
//			param:     map[string]int{"a": 1, "": 2},
//			error: errors.Map{
//				"": NewErrorValidator(notEmpty, "", nil),
//			},
//		},
//	}
//
//	for _, tc := range tests {
//		t.Run(tc.name, func(t *testing.T) {
//			err := tc.validator.ValidateT(tc.param)
//			assert.Equal(t, tc.error, err)
//		})
//	}
//}
//
//func TestMapKeyProperty(t *testing.T) {
//	v := NewMapKey[map[string]int, string, int](NewNotEmpty[string]())
//	assert.Equal(t, "MapKey", v.Name())
//}
