// Copyright 2016 Qiang Xue, Google LLC. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package validation

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMultipleOf(t *testing.T) {
	r := MultipleOf(10)
	assert.Equal(t, "must be multiple of 10", r.Validate(11).Error())
	assert.Equal(t, nil, r.Validate(20))
	assert.Equal(t, "cannot convert float32 to int64", r.Validate(float32(20)).Error())

	r2 := MultipleOf("some string ....")
	assert.Equal(t, "type not supported: string", r2.Validate(10).Error())

	r3 := MultipleOf(uint(10))
	assert.Equal(t, "must be multiple of 10", r3.Validate(uint(11)).Error())
	assert.Equal(t, nil, r3.Validate(uint(20)))
	assert.Equal(t, "cannot convert float32 to uint64", r3.Validate(float32(20)).Error())
}

func TestMultipleOf_Pointer(t *testing.T) {
	ten, eleven, uten := 10, 11, uint(10)
	assert.NoError(t, MultipleOf(10).Validate(&ten))
	assert.EqualError(t, MultipleOf(10).Validate(&eleven), "must be multiple of 10")
	assert.NoError(t, MultipleOf(uint(5)).Validate(&uten))
	assert.NoError(t, MultipleOf(10).Validate((*int)(nil)))
	assert.NoError(t, MultipleOf(10).Validate(nil))
	assert.EqualError(t, MultipleOf(10).Validate(sql.NullInt64{Int64: 11, Valid: true}), "must be multiple of 10")
	assert.NoError(t, MultipleOf(10).Validate(sql.NullInt64{}))

	order := struct{ Packs, Extra *int }{Packs: &ten}
	assert.NoError(t, ValidateStruct(&order, Field(&order.Packs, MultipleOf(5)), Field(&order.Extra, MultipleOf(5))))
}

func TestMultipleOfZero(t *testing.T) {
	assert.EqualError(t, MultipleOf(0).Validate(4), "multiple of base must not be zero")
	assert.EqualError(t, MultipleOf(uint(0)).Validate(uint(4)), "multiple of base must not be zero")
	assert.Nil(t, MultipleOf(10).Validate(20))
}

func TestMultipleOfNilBase(t *testing.T) {
	var err error
	assert.NotPanics(t, func() { err = MultipleOf(nil).Validate(4) })
	assert.EqualError(t, err, "type not supported: <nil>")
}

func Test_MultipleOf_Error(t *testing.T) {
	r := MultipleOf(10)
	assert.Equal(t, "must be multiple of 10", r.Validate(3).Error())

	r = r.Error("some error string ...")
	assert.Equal(t, "some error string ...", r.err.Message())
}

func TestMultipleOfRule_ErrorObject(t *testing.T) {
	r := MultipleOf(10)
	err := NewError("code", "abc")
	r = r.ErrorObject(err)

	assert.Equal(t, err, r.err)
	assert.Equal(t, err.Code(), r.err.Code())
	assert.Equal(t, err.Message(), r.err.Message())
}
