// Copyright 2016 Qiang Xue. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package ozzo

import (
	"fmt"
	"reflect"
)

// ErrInInvalid is the error that returns in case of an invalid value for "in" rule.
var ErrInInvalid = NewError("validation_in_invalid", "must be a valid value")

// InVariadic returns a validation rule that checks if a value can be found in the given list of values.
// Expects to get arguments like this: InVariadic(1, 2, 3). Use `In` if you want to pass a slice or an array.
// reflect.DeepEqual() will be used to determine if two values are equal.
// For more details please refer to https://golang.org/pkg/reflect/#DeepEqual
// An empty value is considered valid. Use the Required rule to make sure a value is not empty.
func InVariadic(values ...interface{}) InRule {
	return InRule{
		elements: values,
		err:      ErrInInvalid,
	}
}

// In returns a validation rule that checks if a value can be found in the given list of values.
// Expects to get arguments like this: In([]int{1, 2, 3}). Use `InVariadic` if you want to pass a variadic arguments.
// reflect.DeepEqual() will be used to determine if two values are equal.
// For more details please refer to https://golang.org/pkg/reflect/#DeepEqual
// An empty value is considered valid. Use the Required rule to make sure a value is not empty.
func In(value interface{}) InRule {
	rule := InRule{
		elements: nil,
		err:      ErrInInvalid,
	}

	value, isNil := Indirect(value)
	if isNil {
		return rule
	}

	v := reflect.ValueOf(value)
	kind := v.Kind()

	switch kind {
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			val := v.Index(i).Interface()
			rule.elements = append(rule.elements, val)
		}
	default:
		rule.initErr = fmt.Errorf("type not supported: %v", v.Type())
	}

	return rule
}

// InRule is a validation rule that validates if a value can be found in the given list of values.
type InRule struct {
	elements []interface{}
	err      Error
	initErr  error
}

// Validate checks if the given value is valid or not.
func (r InRule) Validate(value interface{}) error {
	if r.initErr != nil {
		return r.initErr
	}

	value, isNil := Indirect(value)
	if isNil || IsEmpty(value) {
		return nil
	}

	for _, e := range r.elements {
		if reflect.DeepEqual(e, value) {
			return nil
		}
	}

	return r.err
}

// Error sets the error message for the rule.
func (r InRule) Error(message string) InRule {
	r.err = r.err.SetMessage(message)
	return r
}

// ErrorObject sets the error struct for the rule.
func (r InRule) ErrorObject(err Error) InRule {
	r.err = err
	return r
}
