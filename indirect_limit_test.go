// Copyright 2016 Qiang Xue. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package validation

import (
	"database/sql"
	"database/sql/driver"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

// assertStoppedValue checks that got is a value Indirect stopped at: not nil, and still
// a pointer, an interface or a driver.Valuer. A caller can tell from it that the walk did
// not reach the end.
func assertStoppedValue(t *testing.T, got interface{}) {
	t.Helper()
	if !assert.NotNil(t, got) {
		return
	}
	_, isValuer := got.(driver.Valuer)
	kind := reflect.ValueOf(got).Kind()
	assert.True(t, kind == reflect.Ptr || kind == reflect.Interface || isValuer, "got %T, which is not a pointer, an interface or a driver.Valuer", got)
}

// Indirect returns the value it stopped at, not a marker that only this package's rules
// can recognize. It is the pointer, interface or driver.Valuer of the last level the walk
// reached, and one more Indirect call goes on from there.
func TestIndirectReturnsTheValueItStopsAt(t *testing.T) {
	n := derefDepthLimit

	t.Run("32 pointers are followed to the end", func(t *testing.T) {
		value, isNil := Indirect(pointerChain(n, 100))
		assert.Equal(t, 100, value)
		assert.False(t, isNil)
	})

	t.Run("33 pointers to a value", func(t *testing.T) {
		value, isNil := Indirect(pointerChain(n+1, 100))
		assert.False(t, isNil)
		assertStoppedValue(t, value)
		assert.Equal(t, reflect.Ptr, reflect.ValueOf(value).Kind())

		leaf, leafIsNil := Indirect(value)
		assert.Equal(t, 100, leaf)
		assert.False(t, leafIsNil)
	})

	t.Run("33 pointers to nil", func(t *testing.T) {
		value, isNil := Indirect(pointerChain(n+1, nil))
		assert.False(t, isNil)
		assertStoppedValue(t, value)
		assert.Equal(t, reflect.Ptr, reflect.ValueOf(value).Kind())

		leaf, leafIsNil := Indirect(value)
		assert.Nil(t, leaf)
		assert.True(t, leafIsNil)
	})

	// One pointer, 15 valuer links (a Value() call and a pointer each) and the leaf pointer:
	// reaching the int takes 33 dereferences, so the walk stops on the leaf pointer itself.
	// It is that very pointer, not a copy or a stand-in.
	t.Run("the leaf pointer behind 33 dereferences", func(t *testing.T) {
		leaf := 7
		got, isNil := Indirect(pointerChain(1, valuerChain{links: n/2 - 1, leaf: &leaf}))
		assert.False(t, isNil)
		assertStoppedValue(t, got)
		if assert.IsType(t, &leaf, got) {
			assert.Equal(t, reflect.ValueOf(&leaf).Pointer(), reflect.ValueOf(got).Pointer())
			assert.Equal(t, leaf, *got.(*int))
		}
	})

	// A Valuer the walk stopped at comes back as it is.
	t.Run("a Valuer behind 32 pointers", func(t *testing.T) {
		for _, valuer := range []interface{}{sql.NullInt64{}, sql.NullInt64{Int64: 1, Valid: true}} {
			value, isNil := Indirect(pointerChain(n, valuer))
			assert.False(t, isNil)
			assertStoppedValue(t, value)
			assert.Equal(t, valuer, value)
		}
	})

	t.Run("a Valuer chain one dereference too long", func(t *testing.T) {
		value, isNil := Indirect(valuerChain{links: n / 2, leaf: int64(1)})
		assert.False(t, isNil)
		assertStoppedValue(t, value)
		assert.Equal(t, valuerChain{links: 0, leaf: int64(1)}, value)
	})

	// A cycle stops on a pointer of the cycle: the very one the caller passed in.
	for _, test := range cyclicPointerValues() {
		t.Run(test.name, func(t *testing.T) {
			value, isNil := Indirect(test.value)
			assert.False(t, isNil)
			assertStoppedValue(t, value)
			if assert.IsType(t, test.value, value) {
				assert.Equal(t, reflect.ValueOf(test.value).Pointer(), reflect.ValueOf(value).Pointer())
			}
		})
	}

	// A cycle of Valuers stops on a Valuer of that cycle.
	for _, test := range cyclicValuerValues() {
		t.Run(test.name, func(t *testing.T) {
			value, isNil := Indirect(test.value)
			assert.False(t, isNil)
			assertStoppedValue(t, value)
			assert.IsType(t, test.value, value)
		})
	}
}
