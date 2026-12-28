// Copyright 2016 Qiang Xue. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package validation

import (
	"reflect"
)

// ErrInInvalid is the error that returns in case of an invalid value for "in" rule.
var ErrInInvalid = NewError("validation_in_invalid", "must be a valid value")

// In returns a validation rule that checks if a value can be found in the given list of values.
// Values are compared using the equality semantics of reflect.DeepEqual().
// For more details please refer to https://golang.org/pkg/reflect/#DeepEqual
// An empty value is considered valid. Use the Required rule to make sure a value is not empty.
func In(values ...interface{}) InRule {
	return InRule{
		elements: values,
		err:      ErrInInvalid,
	}
}

// InRule is a validation rule that validates if a value can be found in the given list of values.
type InRule struct {
	elements []interface{}
	err      Error
}

// Validate checks if the given value is valid or not.
func (r InRule) Validate(value interface{}) error {
	value, isNil, tooDeep := indirect(value)
	if tooDeep {
		return errDerefDepthExceeded
	}
	if isNil || IsEmpty(value) {
		return nil
	}

	if containsValue(r.elements, value) {
		return nil
	}
	return r.err
}

func containsValue(elements []interface{}, value interface{}) bool {
	// DeepEqual only matches a string with another string of the same type.
	if s, ok := value.(string); ok {
		for _, elem := range elements {
			if candidate, ok := elem.(string); ok && candidate == s {
				return true
			}
		}
		return false
	}
	for _, elem := range elements {
		if reflect.DeepEqual(elem, value) {
			return true
		}
	}
	return false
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
