// Copyright 2016 Qiang Xue. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package validation

import (
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestMatch(t *testing.T) {
	var v2 *string
	tests := []struct {
		tag   string
		re    string
		value interface{}
		err   string
	}{
		{"t1", "[a-z]+", "abc", ""},
		{"t2", "[a-z]+", "", ""},
		{"t3", "[a-z]+", v2, ""},
		{"t4", "[a-z]+", "123", "must be in a valid format"},
		{"t5", "[a-z]+", []byte("abc"), ""},
		{"t6", "[a-z]+", []byte("123"), "must be in a valid format"},
		{"t7", "[a-z]+", []byte(""), ""},
		{"t8", "[a-z]+", nil, ""},
	}

	for _, test := range tests {
		r := Match(regexp.MustCompile(test.re))
		err := r.Validate(test.value)
		assertError(t, test.err, err, test.tag)
	}
}

type matchEmptyChecker struct{}

func (matchEmptyChecker) IsEmpty() bool { return true }

type matchNonEmptyStruct struct{ X int }

func TestMatchEmptyValues(t *testing.T) {
	re := regexp.MustCompile("[a-z]+")
	zero := 0
	for _, test := range []struct {
		tag   string
		value interface{}
		err   string
	}{
		{"int zero", 0, ""},
		{"int64 zero", int64(0), ""},
		{"uint zero", uint(0), ""},
		{"float zero", 0.0, ""},
		{"false", false, ""},
		{"empty int slice", []int{}, ""},
		{"empty string map", map[string]int{}, ""},
		{"empty byte slice", []byte{}, ""},
		{"empty string", "", ""},
		{"empty array", [0]int{}, ""},
		{"nil interface", nil, ""},
		{"nil pointer", (*int)(nil), ""},
		{"pointer to empty", &zero, ""},
		{"zero time", time.Time{}, ""},
		{"EmptyChecker true", matchEmptyChecker{}, ""},
		{"non-empty int", 123, "must be in a valid format"},
		{"non-empty int slice", []int{1}, "must be in a valid format"},
		{"non-empty map", map[string]int{"a": 1}, "must be in a valid format"},
		{"non-empty array", [2]int{1, 2}, "must be in a valid format"},
		// IsEmpty defines an empty array as len == 0; [2]int{} has len 2.
		{"zero-filled two-element array", [2]int{}, "must be in a valid format"},
		{"struct without EmptyChecker", matchNonEmptyStruct{}, "must be in a valid format"},
		{"true", true, "must be in a valid format"},
	} {
		err := Match(re).Validate(test.value)
		assertError(t, test.err, err, test.tag)
	}
}

func Test_MatchRule_Error(t *testing.T) {
	r := Match(regexp.MustCompile("[a-z]+"))
	assert.Equal(t, "must be in a valid format", r.Validate("13").Error())
	r = r.Error("123")
	assert.Equal(t, "123", r.err.Message())
}

func TestMatchRule_ErrorObject(t *testing.T) {
	r := Match(regexp.MustCompile("[a-z]+"))

	err := NewError("code", "abc")
	r = r.ErrorObject(err)

	assert.Equal(t, err, r.err)
	assert.Equal(t, err.Code(), r.err.Code())
	assert.Equal(t, err.Message(), r.err.Message())
}
