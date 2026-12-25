// Copyright 2016 Qiang Xue. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package validation

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidate(t *testing.T) {
	slice := []String123{String123("abc"), String123("123"), String123("xyz")}
	ctxSlice := []Model4{{A: "abc"}, {A: "def"}}
	mp := map[string]String123{"c": String123("abc"), "b": String123("123"), "a": String123("xyz")}
	mpCtx := map[string]StringValidateContext{"c": StringValidateContext("abc"), "b": StringValidateContext("123"), "a": StringValidateContext("xyz")}
	var (
		ptr     *string
		noCtx   StringValidate        = "abc"
		withCtx StringValidateContext = "xyz"
	)
	tests := []struct {
		tag            string
		value          interface{}
		err            string
		errWithContext string
	}{
		{"t1", 123, "", ""},
		{"t2", String123("123"), "", ""},
		{"t3", String123("abc"), "error 123", "error 123"},
		{"t4", []String123{}, "", ""},
		{"t4.1", []StringValidateContext{}, "", ""},
		{"t4.2", map[string]StringValidateContext{}, "", ""},
		{"t5", slice, "0: error 123; 2: error 123.", "0: error 123; 2: error 123."},
		{"t6", &slice, "0: error 123; 2: error 123.", "0: error 123; 2: error 123."},
		{"t7", ctxSlice, "", "1: (A: error abc.)."},
		{"t8", mp, "a: error 123; c: error 123.", "a: error 123; c: error 123."},
		{"t8.1", mpCtx, "a: must be abc; b: must be abc.", "a: must be abc with context; b: must be abc with context."},
		{"t9", &mp, "a: error 123; c: error 123.", "a: error 123; c: error 123."},
		{"t10", map[string]String123{}, "", ""},
		{"t11", ptr, "", ""},
		{"t12", noCtx, "called validate", "called validate"},
		{"t13", withCtx, "must be abc", "must be abc with context"},
	}
	for _, test := range tests {
		err := Validate(test.value)
		assertError(t, test.err, err, test.tag)
		// rules that are not context-aware should still be applied in context-aware validation
		err = ValidateWithContext(context.Background(), test.value)
		assertError(t, test.errWithContext, err, test.tag)
	}

	// with rules
	err := Validate("123", &validateAbc{}, &validateXyz{})
	assert.EqualError(t, err, "error abc")
	err = Validate("abc", &validateAbc{}, &validateXyz{})
	assert.EqualError(t, err, "error xyz")
	err = Validate("abcxyz", &validateAbc{}, &validateXyz{})
	assert.NoError(t, err)

	err = Validate("123", &validateAbc{}, Skip, &validateXyz{})
	assert.EqualError(t, err, "error abc")
	err = Validate("abc", &validateAbc{}, Skip, &validateXyz{})
	assert.NoError(t, err)

	err = Validate("123", &validateAbc{}, Skip.When(true), &validateXyz{})
	assert.EqualError(t, err, "error abc")
	err = Validate("abc", &validateAbc{}, Skip.When(true), &validateXyz{})
	assert.NoError(t, err)

	err = Validate("123", &validateAbc{}, Skip.When(false), &validateXyz{})
	assert.EqualError(t, err, "error abc")
	err = Validate("abc", &validateAbc{}, Skip.When(false), &validateXyz{})
	assert.EqualError(t, err, "error xyz")
}

func stringEqual(str string) RuleFunc {
	return func(value interface{}) error {
		s, _ := value.(string)
		if s != str {
			return errors.New("unexpected string")
		}
		return nil
	}
}

func TestBy(t *testing.T) {
	abcRule := By(func(value interface{}) error {
		s, _ := value.(string)
		if s != "abc" {
			return errors.New("must be abc")
		}
		return nil
	})
	assert.Nil(t, Validate("abc", abcRule))
	err := Validate("xyz", abcRule)
	if assert.NotNil(t, err) {
		assert.Equal(t, "must be abc", err.Error())
	}

	xyzRule := By(stringEqual("xyz"))
	assert.Nil(t, Validate("xyz", xyzRule))
	assert.NotNil(t, Validate("abc", xyzRule))
	assert.Nil(t, ValidateWithContext(context.Background(), "xyz", xyzRule))
	assert.NotNil(t, ValidateWithContext(context.Background(), "abc", xyzRule))
}

type key int

func TestByWithContext(t *testing.T) {
	k := key(1)
	abcRule := WithContext(func(ctx context.Context, value interface{}) error {
		if ctx.Value(k) != value.(string) {
			return errors.New("must be abc")
		}
		return nil
	})
	ctx := context.WithValue(context.Background(), k, "abc")
	assert.Nil(t, ValidateWithContext(ctx, "abc", abcRule))
	err := ValidateWithContext(ctx, "xyz", abcRule)
	if assert.NotNil(t, err) {
		assert.Equal(t, "must be abc", err.Error())
	}

	assert.NotNil(t, Validate("abc", abcRule))
}

func Test_skipRule_Validate(t *testing.T) {
	assert.Nil(t, Skip.Validate(100))
}

func assertError(t *testing.T, expected string, err error, tag string) {
	if expected == "" {
		assert.NoError(t, err, tag)
	} else {
		assert.EqualError(t, err, expected, tag)
	}
}

type validateAbc struct{}

func (v *validateAbc) Validate(obj interface{}) error {
	if !strings.Contains(obj.(string), "abc") {
		return errors.New("error abc")
	}
	return nil
}

type validateContextAbc struct{}

func (v *validateContextAbc) Validate(obj interface{}) error {
	return v.ValidateWithContext(context.Background(), obj)
}

func (v *validateContextAbc) ValidateWithContext(_ context.Context, obj interface{}) error {
	if !strings.Contains(obj.(string), "abc") {
		return errors.New("error abc")
	}
	return nil
}

type validateXyz struct{}

func (v *validateXyz) Validate(obj interface{}) error {
	if !strings.Contains(obj.(string), "xyz") {
		return errors.New("error xyz")
	}
	return nil
}

type validateContextXyz struct{}

func (v *validateContextXyz) Validate(obj interface{}) error {
	return v.ValidateWithContext(context.Background(), obj)
}

func (v *validateContextXyz) ValidateWithContext(_ context.Context, obj interface{}) error {
	if !strings.Contains(obj.(string), "xyz") {
		return errors.New("error xyz")
	}
	return nil
}

type validateInternalError struct{}

func (v *validateInternalError) Validate(obj interface{}) error {
	if strings.Contains(obj.(string), "internal") {
		return NewInternalError(errors.New("error internal"))
	}
	return nil
}

type Model1 struct {
	A string
	B string
	c string
	D *string
	E String123
	F *String123
	G string `json:"g"`
	H []string
	I map[string]string
}

type String123 string

func (s String123) Validate() error {
	if !strings.Contains(string(s), "123") {
		return errors.New("error 123")
	}
	return nil
}

type Model2 struct {
	Model3
	M3 Model3
	B  string
}

type Model3 struct {
	A string
}

func (m Model3) Validate() error {
	return ValidateStruct(&m,
		Field(&m.A, &validateAbc{}),
	)
}

type Model4 struct {
	A string
}

func (m Model4) ValidateWithContext(ctx context.Context) error {
	return ValidateStructWithContext(ctx, &m,
		Field(&m.A, &validateContextAbc{}),
	)
}

type Model5 struct {
	Model4
	M4 Model4
	B  string
}

type StringValidate string

func (s StringValidate) Validate() error {
	return errors.New("called validate")
}

type StringValidateContext string

func (s StringValidateContext) Validate() error {
	if string(s) != "abc" {
		return errors.New("must be abc")
	}
	return nil
}

func (s StringValidateContext) ValidateWithContext(context.Context) error {
	if string(s) != "abc" {
		return errors.New("must be abc with context")
	}
	return nil
}

// failingValidatable always fails, to tell whether Validate reached it.
type failingValidatable struct{}

func (failingValidatable) Validate() error { return errors.New("failingValidatable") }

// failingValidatableWithContext always fails through the context variant.
type failingValidatableWithContext struct{}

func (failingValidatableWithContext) ValidateWithContext(context.Context) error {
	return errors.New("failingValidatableWithContext")
}

func TestValidateDerefDepthLimit(t *testing.T) {
	ctx := context.Background()
	// Within the limit the value is reached, so its own error surfaces: 31 and 32 pointers.
	for _, depth := range []int{31, 32} {
		assert.EqualError(t, Validate(pointerChain(depth, failingValidatable{})), "failingValidatable", "Validatable behind %d pointers", depth)
		assert.EqualError(t, ValidateWithContext(ctx, pointerChain(depth, failingValidatable{})), "failingValidatable", "Validatable behind %d pointers", depth)
		assert.EqualError(t, ValidateWithContext(ctx, pointerChain(depth, failingValidatableWithContext{})), "failingValidatableWithContext", "ValidatableWithContext behind %d pointers", depth)
	}
	// One level more and it is not reached: the internal error, never nil.
	for _, depth := range []int{33, 64} {
		for _, validatable := range []interface{}{failingValidatable{}, failingValidatableWithContext{}} {
			assert.EqualError(t, Validate(pointerChain(depth, validatable)), derefDepthMessage, "%T behind %d pointers", validatable, depth)
			assert.EqualError(t, ValidateWithContext(ctx, pointerChain(depth, validatable)), derefDepthMessage, "%T behind %d pointers", validatable, depth)
			assert.Equal(t, errDerefDepthExceeded, ValidateWithContext(ctx, pointerChain(depth, validatable)), "%T behind %d pointers", validatable, depth)
		}
	}
	// A value with nothing to validate gives no error at the limit.
	assert.NoError(t, Validate(pointerChain(32, 100)))
	assert.NoError(t, ValidateWithContext(ctx, pointerChain(32, nil)))
}

func TestValidateFailsClosedOnCyclicValues(t *testing.T) {
	ctx := context.Background()
	for _, test := range cyclicPointerValues() {
		t.Run(test.name, func(t *testing.T) {
			assert.EqualError(t, Validate(test.value), derefDepthMessage)
			assert.EqualError(t, ValidateWithContext(ctx, test.value), derefDepthMessage)
			for _, r := range derefRules() {
				assert.EqualError(t, Validate(test.value, r.rule), derefDepthMessage, r.name)
			}
		})
	}
	// A cyclic Valuer is not a pointer: only the rules reach it.
	for _, test := range cyclicValuerValues() {
		t.Run(test.name, func(t *testing.T) {
			for _, r := range derefRules() {
				assert.EqualError(t, Validate(test.value, r.rule), derefDepthMessage, r.name)
				assert.EqualError(t, ValidateWithContext(ctx, test.value, r.rule), derefDepthMessage, r.name)
			}
		})
	}
}

type ptrValidatable struct {
	A string
}

func (p *ptrValidatable) Validate() error {
	return ValidateStruct(p, Field(&p.A, Required))
}

type ptrValidatableWithContext struct {
	A string
}

func (p *ptrValidatableWithContext) ValidateWithContext(ctx context.Context) error {
	return ValidateStructWithContext(ctx, p, Field(&p.A, Required))
}

type validatableSlice []string

func (s validatableSlice) Validate() error {
	if s == nil {
		return errors.New("nil slice")
	}
	return nil
}

type validatableSliceWithContext []string

func (s validatableSliceWithContext) ValidateWithContext(context.Context) error {
	if s == nil {
		return errors.New("nil slice")
	}
	return nil
}

func TestValidateNilValidatableElements(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		tag            string
		value          interface{}
		err            string
		errWithContext string
	}{
		// Slices of pointers
		{"slice_val_recv_only_nil", []*Model3{nil}, "", ""},
		{"slice_val_recv_mixed", []*Model3{nil, {A: "bad"}, {A: "abc"}}, "1: (A: error abc.).", "1: (A: error abc.)."},
		{"slice_ptr_recv_only_nil", []*ptrValidatable{nil}, "", ""},
		{"slice_ptr_recv_mixed", []*ptrValidatable{nil, {A: ""}, {A: "ok"}}, "1: (A: cannot be blank.).", "1: (A: cannot be blank.)."},
		{"slice_ctx_val_recv_only_nil", []*Model4{nil}, "", ""},
		{"slice_ctx_val_recv_mixed", []*Model4{nil, {A: "bad"}, {A: "abc"}}, "", "1: (A: error abc.)."},
		{"slice_ctx_ptr_recv_mixed", []*ptrValidatableWithContext{nil, {A: ""}, {A: "ok"}}, "", "1: (A: cannot be blank.)."},

		// Arrays of pointers
		{"array_val_recv", [2]*Model3{nil, {A: "bad"}}, "1: (A: error abc.).", "1: (A: error abc.)."},
		{"array_ctx_val_recv", [2]*Model4{nil, {A: "bad"}}, "", "1: (A: error abc.)."},

		// Maps of pointers
		{"map_val_recv_only_nil", map[string]*Model3{"a": nil}, "", ""},
		{"map_val_recv_mixed", map[string]*Model3{"a": nil, "b": {A: "bad"}, "c": {A: "abc"}}, "b: (A: error abc.).", "b: (A: error abc.)."},
		{"map_ptr_recv_mixed", map[string]*ptrValidatable{"a": nil, "b": {A: ""}}, "b: (A: cannot be blank.).", "b: (A: cannot be blank.)."},
		{"map_ctx_val_recv_mixed", map[string]*Model4{"a": nil, "b": {A: "bad"}}, "", "b: (A: error abc.)."},
		{"map_ctx_ptr_recv_mixed", map[string]*ptrValidatableWithContext{"a": nil, "b": {A: ""}}, "", "b: (A: cannot be blank.)."},

		// Slices and maps of interfaces containing untyped nil and typed nil pointers
		{"slice_iface", []Validatable{nil, (*Model3)(nil), (*ptrValidatable)(nil), &Model3{A: "bad"}}, "3: (A: error abc.).", "3: (A: error abc.)."},
		{"map_iface", map[string]Validatable{"a": nil, "b": (*Model3)(nil), "c": (*ptrValidatable)(nil), "d": &Model3{A: "bad"}}, "d: (A: error abc.).", "d: (A: error abc.)."},
		{"slice_ctx_iface", []ValidatableWithContext{nil, (*Model4)(nil), (*ptrValidatableWithContext)(nil), &Model4{A: "bad"}}, "", "3: (A: error abc.)."},
		{"map_ctx_iface", map[string]ValidatableWithContext{"a": nil, "b": (*Model4)(nil), "c": (*ptrValidatableWithContext)(nil), "d": &Model4{A: "bad"}}, "", "d: (A: error abc.)."},

		// Non-pointer nilable types implementing Validatable are still validated, matching top-level Validate
		{"slice_nil_validatable_slice", []validatableSlice{nil}, "0: nil slice.", "0: nil slice."},
		{"slice_iface_nil_validatable_slice", []Validatable{validatableSlice(nil)}, "0: nil slice.", "0: nil slice."},
		{"map_nil_validatable_slice", map[string]validatableSlice{"a": nil}, "a: nil slice.", "a: nil slice."},
		{"slice_ctx_nil_validatable_slice", []validatableSliceWithContext{nil}, "", "0: nil slice."},
		{"slice_ctx_iface_nil_validatable_slice", []ValidatableWithContext{validatableSliceWithContext(nil)}, "", "0: nil slice."},
		{"map_ctx_nil_validatable_slice", map[string]validatableSliceWithContext{"a": nil}, "", "a: nil slice."},
	}

	for _, test := range tests {
		t.Run(test.tag, func(t *testing.T) {
			assertError(t, test.err, Validate(test.value), test.tag)
			assertError(t, test.errWithContext, ValidateWithContext(ctx, test.value), test.tag)
		})
	}

	// Struct fields holding slices/maps of pointers (e.g. unmarshaled from JSON with null elements)
	type holder struct {
		Items []*Model3
		ByKey map[string]*Model3
	}
	h := holder{
		Items: []*Model3{nil, {A: "bad"}},
		ByKey: map[string]*Model3{"a": nil, "b": {A: "abc"}},
	}
	err := ValidateStruct(&h, Field(&h.Items), Field(&h.ByKey))
	assertError(t, "Items: (1: (A: error abc.).).", err, "struct_fields")

	// Explicit Each(NotNil) still rejects nil elements alongside invalid non-nil ones
	err = ValidateStruct(&h, Field(&h.Items, Each(NotNil)))
	assertError(t, "Items: (0: is required; 1: (A: error abc.).).", err, "struct_field_each_not_nil")
}
