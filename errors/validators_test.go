package errors

//
//import (
//	"github.com/aeralia/errors/errors"
//	"github.com/stretchr/testify/assert"
//
//	"testing"
//)
//
//type ValidatorErrors2 []error
//type ValidatorErrors3 []error
//
//func TestAssertValidator(t *testing.T) {
//
//	var errz error
//	errz = b()
//
//	IsNil := errz == nil
//
//	errors222 := ValidatorErrors2{}
//	errors22 := errors.Errors{}
//	errors := []error{}
//
//	errorsValidator, ok := any(errors).(ValidatorErrors2)
//	errorsValidator2, ok1 := any(errors).(ValidatorErrors3)
//	errorsValidator1, ok12 := any(errors22).(ValidatorErrors2)
//	errorsValidator21, ok11 := any(errors22).(ValidatorErrors3)
//	errorsValidator212, ok112 := any(errors222).([]error)
//	assert.True(t, ok)
//	assert.True(t, ok1)
//	assert.True(t, ok12)
//	assert.True(t, ok11)
//	assert.True(t, ok112)
//	assert.NotNil(t, errorsValidator1)
//	assert.NotNil(t, errorsValidator21)
//	assert.NotNil(t, errorsValidator)
//	assert.NotNil(t, errorsValidator2)
//	assert.NotNil(t, errorsValidator212)
//	assert.NotNil(t, errz)
//	assert.NotNil(t, IsNil)
//}
//
//func b() error {
//
//	return a()
//}
//
//func a() *Validator {
//
//	return nil
//}
