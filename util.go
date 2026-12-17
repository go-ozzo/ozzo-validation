// Copyright 2016 Qiang Xue. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package validation

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"reflect"
	"time"
)

var (
	bytesType = reflect.TypeOf([]byte(nil))
)

// EnsureString ensures the given value is a string.
// If the value is a byte slice, it will be typecast into a string.
// An error is returned otherwise.
func EnsureString(value interface{}) (string, error) {
	v := reflect.ValueOf(value)
	if v.Kind() == reflect.String {
		return v.String(), nil
	}
	if v.Kind() == reflect.Slice && v.Type() == bytesType {
		return string(v.Interface().([]byte)), nil
	}
	return "", errors.New("must be either a string or byte slice")
}

// StringOrBytes typecasts a value into a string or byte slice.
// Boolean flags are returned to indicate if the typecasting succeeds or not.
func StringOrBytes(value interface{}) (isString bool, str string, isBytes bool, bs []byte) {
	v := reflect.ValueOf(value)
	if v.Kind() == reflect.String {
		str = v.String()
		isString = true
	} else if v.Kind() == reflect.Slice && v.Type() == bytesType {
		bs = v.Interface().([]byte)
		isBytes = true
	}
	return
}

// LengthOfValue returns the length of a value that is a string, slice, map, or array.
// An error is returned for all other types.
func LengthOfValue(value interface{}) (int, error) {
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.String, reflect.Slice, reflect.Map, reflect.Array:
		return v.Len(), nil
	}
	return 0, fmt.Errorf("cannot get the length of %v", v.Kind())
}

// ToInt converts the given value to an int64.
// An error is returned for all incompatible types.
func ToInt(value interface{}) (int64, error) {
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int(), nil
	}
	return 0, fmt.Errorf("cannot convert %v to int64", v.Kind())
}

// ToUint converts the given value to an uint64.
// An error is returned for all incompatible types.
func ToUint(value interface{}) (uint64, error) {
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return v.Uint(), nil
	}
	return 0, fmt.Errorf("cannot convert %v to uint64", v.Kind())
}

// ToFloat converts the given value to a float64.
// An error is returned for all incompatible types.
func ToFloat(value interface{}) (float64, error) {
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Float32, reflect.Float64:
		return v.Float(), nil
	}
	return 0, fmt.Errorf("cannot convert %v to float64", v.Kind())
}

// IsEmpty checks if a value is empty or not.
// A value is considered empty if
// - integer, float: zero
// - bool: false
// - string, array: len() == 0
// - slice, map: nil or len() == 0
// - interface, pointer: nil or the referenced value is empty
// - time.Time: the zero time
// - a struct implementing EmptyChecker: its IsEmpty method returns true
//
// Any other struct is not empty.
// Pointers and interfaces are followed for at most 32 levels. A longer
// chain, or one that refers back at itself, is cut there and reported as not empty.
// The rules never reach that limit: Indirect stops first and the rule returns
// an internal error.
func IsEmpty(value interface{}) bool {
	v := reflect.ValueOf(value)
	for depth := 0; v.Kind() == reflect.Interface || v.Kind() == reflect.Ptr; depth++ {
		if v.IsNil() {
			return true
		}
		if depth == maxDerefDepth {
			return false
		}
		value = v.Elem().Interface()
		v = reflect.ValueOf(value)
	}
	switch v.Kind() {
	case reflect.String, reflect.Array, reflect.Map, reflect.Slice:
		return v.Len() == 0
	case reflect.Bool:
		return !v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Invalid:
		return true
	case reflect.Struct:
		if t, ok := value.(time.Time); ok {
			return t.IsZero()
		}
		if ec, ok := value.(EmptyChecker); ok {
			return ec.IsEmpty()
		}
	}

	return false
}

// EmptyChecker is implemented by a struct type that defines when its value is empty,
// for example a struct whose zero value means "not set". IsEmpty, and so Required,
// NilOrNotEmpty, Empty and every rule that skips empty values, use it.
// Implement it on the value receiver: IsEmpty sees the struct value, not a pointer to it.
// It is honored only for struct types, and only through the value receiver: a named
// non-struct type (such as type ID string) with an IsEmpty method is checked by its kind
// as usual, and an IsEmpty defined on a pointer receiver is ignored.
type EmptyChecker interface {
	IsEmpty() bool
}

// Indirect returns the value that the given interface or pointer references to.
// If the value implements driver.Valuer, it will deal with the value returned by
// the Value() method instead. A boolean value is also returned to indicate if
// the value is nil or not (only applicable to interface, pointer, map, and slice).
// If the value is neither an interface nor a pointer, it will be returned back.
// At most 32 dereferences are made; each pointer or interface level and
// each call to Value() counts as one. A chain that needs one more is not followed
// any further: Indirect then returns an internal sentinel value, with false, without
// calling Value() on the value it stopped at.
func Indirect(value interface{}) (interface{}, bool) {
	for depth := 0; ; depth++ {
		rv := reflect.ValueOf(value)
		switch rv.Kind() {
		case reflect.Invalid:
			return nil, true
		case reflect.Ptr, reflect.Interface:
			if rv.IsNil() {
				return nil, true
			}
			if depth == maxDerefDepth {
				return derefLimit, false
			}
			value = rv.Elem().Interface()
			continue
		case reflect.Slice, reflect.Map, reflect.Func, reflect.Chan:
			if rv.IsNil() {
				return nil, true
			}
		}

		valuer, ok := value.(driver.Valuer)
		if !ok {
			return value, false
		}
		if depth == maxDerefDepth {
			return derefLimit, false
		}
		unwrapped, err := valuer.Value()
		if unwrapped == nil || err != nil {
			return nil, true
		}
		value = unwrapped
	}
}

// maxDerefDepth is how many dereferences are made before the library stops following
// pointers and interfaces: in IsEmpty, in Indirect (where a call to a driver.Valuer's
// Value() method counts as a dereference too), and in Validate and ValidateWithContext.
// A value that points back at itself would keep dereferencing until the stack overflows.
// A chain of exactly this many dereferences is still followed to its end. One that needs
// more is cut here, and the value is reported as too deeply nested rather than as valid.
const maxDerefDepth = 32

// derefLimitReached is the type of derefLimit.
type derefLimitReached struct{}

// derefLimit is what Indirect returns, with false, for a value that is still a pointer,
// an interface or a driver.Valuer after maxDerefDepth dereferences. The rules recognize
// it with derefError.
var derefLimit = derefLimitReached{}

// errDerefDepthExceeded is returned by the rules, by Validate and by ValidateWithContext
// for a value that Indirect, or the pointer following after the rules, could not get
// through within maxDerefDepth dereferences: a value the library could not reach is not
// reported as valid.
var errDerefDepthExceeded = NewInternalError(fmt.Errorf("the value is nested more than %d pointers, interfaces or driver.Valuer values deep", maxDerefDepth))

// derefError returns the error a rule must return for a value that Indirect stopped at,
// and nil for any other value. Call it right after Indirect, before anything else looks
// at the value.
func derefError(value interface{}) error {
	if value == derefLimit {
		return errDerefDepthExceeded
	}
	return nil
}
