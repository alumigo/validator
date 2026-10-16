package validator

//
//import (
//	"testing"
//
//	"github.com/alumigo/errors"
//	"github.com/stretchr/testify/assert"
//)
//
//func TestMapItem(t *testing.T) {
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
//			name:      "success - all values valid",
//			validator: NewMapItem[map[string]string, string, string](notEmpty),
//			param:     map[string]string{"a": "hello", "b": "world"},
//			error:     nil,
//		},
//		{
//			name:      "success - empty map",
//			validator: NewMapItem[map[string]string, string, string](notEmpty),
//			param:     map[string]string{},
//			error:     nil,
//		},
//		{
//			name:      "fail - one value invalid",
//			validator: NewMapItem[map[string]string, string, string](notEmpty),
//			param:     map[string]string{"a": "hello", "b": ""},
//			error: errors.Map{
//				"b": NewErrorValidator(notEmpty, "", nil),
//			},
//		},
//		{
//			name:      "fail - all values invalid",
//			validator: NewMapItem[map[string]string, string, string](notEmpty),
//			param:     map[string]string{"a": "", "b": ""},
//			error: errors.Map{
//				"a": NewErrorValidator(notEmpty, "", nil),
//				"b": NewErrorValidator(notEmpty, "", nil),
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
//func TestMapItemProperty(t *testing.T) {
//	v := NewMapItem[map[string]string, string, string](NewNotEmpty[string]())
//	assert.Equal(t, "MapItem", v.Name())
//}
