// Copyright 2018 Qiang Xue, Google LLC. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package ozzo

import (
	"fmt"
	"reflect"
)

// ErrNotInInvalid is the error that returns when a value is in a list.
var ErrNotInInvalid = NewError("validation_not_in_invalid", "must not be in list")

// NotInVariadic returns a validation rule that checks if a value is absent from the given list of values.
// Expects to get arguments like this: NotInVariadic(1, 2, 3). Use `NotIn` if you want to pass a slice or an array.
// reflect.DeepEqual() will be used to determine if two values are equal.
// For more details please refer to https://golang.org/pkg/reflect/#DeepEqual
// An empty value is considered valid. Use the Required rule to make sure a value is not empty.
func NotInVariadic(values ...interface{}) NotInRule {
	return NotInRule{
		elements: values,
		err:      ErrNotInInvalid,
	}
}

// NotIn returns a validation rule that checks if a value is absent from the given list of values.
// Expects to get arguments like this: NotIn([]int{1, 2, 3}). Use `NotInVariadic` if you want to pass a variadic arguments.
// reflect.DeepEqual() will be used to determine if two values are equal.
// For more details please refer to https://golang.org/pkg/reflect/#DeepEqual
// An empty value is considered valid. Use the Required rule to make sure a value is not empty.
func NotIn(value interface{}) NotInRule {
	rule := NotInRule{
		elements: nil,
		err:      ErrNotInInvalid,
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

// NotInRule is a validation rule that checks if a value is absent from the given list of values.
type NotInRule struct {
	elements []interface{}
	err      Error
	initErr  error
}

// Validate checks if the given value is valid or not.
func (r NotInRule) Validate(value interface{}) error {
	if r.initErr != nil {
		return r.initErr
	}

	value, isNil := Indirect(value)
	if isNil || IsEmpty(value) {
		return nil
	}

	for _, e := range r.elements {
		if reflect.DeepEqual(e, value) {
			return r.err
		}
	}
	return nil
}

// Error sets the error message for the rule.
func (r NotInRule) Error(message string) NotInRule {
	r.err = r.err.SetMessage(message)
	return r
}

// ErrorObject sets the error struct for the rule.
func (r NotInRule) ErrorObject(err Error) NotInRule {
	r.err = err
	return r
}
