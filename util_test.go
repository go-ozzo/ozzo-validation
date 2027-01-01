// Copyright 2016 Qiang Xue. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package validation

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestEnsureString(t *testing.T) {
	str := "abc"
	bytes := []byte("abc")

	tests := []struct {
		tag      string
		value    interface{}
		expected string
		hasError bool
	}{
		{"t1", "abc", "abc", false},
		{"t2", &str, "", true},
		{"t3", bytes, "abc", false},
		{"t4", &bytes, "", true},
		{"t5", 100, "", true},
		// #233: nil must report an error, not panic; a nil byte slice is an empty string
		{"t6", nil, "", true},
		{"t7", []byte(nil), "", false},
	}
	for _, test := range tests {
		s, err := EnsureString(test.value)
		if test.hasError {
			assert.NotNil(t, err, test.tag)
		} else {
			assert.Nil(t, err, test.tag)
			assert.Equal(t, test.expected, s, test.tag)
		}
	}
}

type MyString string

func TestStringOrBytes(t *testing.T) {
	str := "abc"
	bytes := []byte("abc")
	var str2 string
	var bytes2 []byte
	var str3 MyString = "abc"
	var str4 *string

	tests := []struct {
		tag      string
		value    interface{}
		str      string
		bs       []byte
		isString bool
		isBytes  bool
	}{
		{"t1", str, "abc", nil, true, false},
		{"t2", &str, "", nil, false, false},
		{"t3", bytes, "", []byte("abc"), false, true},
		{"t4", &bytes, "", nil, false, false},
		{"t5", 100, "", nil, false, false},
		{"t6", str2, "", nil, true, false},
		{"t7", &str2, "", nil, false, false},
		{"t8", bytes2, "", nil, false, true},
		{"t9", &bytes2, "", nil, false, false},
		{"t10", str3, "abc", nil, true, false},
		{"t11", &str3, "", nil, false, false},
		{"t12", str4, "", nil, false, false},
	}
	for _, test := range tests {
		isString, str, isBytes, bs := StringOrBytes(test.value)
		assert.Equal(t, test.str, str, test.tag)
		assert.Equal(t, test.bs, bs, test.tag)
		assert.Equal(t, test.isString, isString, test.tag)
		assert.Equal(t, test.isBytes, isBytes, test.tag)
	}
}

func TestDefinedByteSlice(t *testing.T) {
	type payload []byte
	data := payload("abc")

	s, err := EnsureString(data)
	assert.NoError(t, err)
	assert.Equal(t, "abc", s)

	isString, _, isBytes, bs := StringOrBytes(data)
	assert.False(t, isString)
	assert.True(t, isBytes)
	assert.Equal(t, []byte("abc"), bs)

	rule := Match(regexp.MustCompile("^abc$"))
	assert.NoError(t, rule.Validate(data))
	assert.Error(t, rule.Validate(payload("xyz")))
	assert.NoError(t, rule.Validate(payload(nil)))
	assert.Error(t, rule.Validate([]int{97, 98, 99}))
}

func TestLengthOfValue(t *testing.T) {
	var a [3]int

	tests := []struct {
		tag    string
		value  interface{}
		length int
		err    string
	}{
		{"t1", "abc", 3, ""},
		{"t2", []int{1, 2}, 2, ""},
		{"t3", map[string]int{"A": 1, "B": 2}, 2, ""},
		{"t4", a, 3, ""},
		{"t5", &a, 0, "cannot get the length of ptr"},
		{"t6", 123, 0, "cannot get the length of int"},
	}

	for _, test := range tests {
		l, err := LengthOfValue(test.value)
		assert.Equal(t, test.length, l, test.tag)
		assertError(t, test.err, err, test.tag)
	}
}

func TestToInt(t *testing.T) {
	var a int

	tests := []struct {
		tag    string
		value  interface{}
		result int64
		err    string
	}{
		{"t1", 1, 1, ""},
		{"t2", int8(1), 1, ""},
		{"t3", int16(1), 1, ""},
		{"t4", int32(1), 1, ""},
		{"t5", int64(1), 1, ""},
		{"t6", &a, 0, "cannot convert ptr to int64"},
		{"t7", uint(1), 0, "cannot convert uint to int64"},
		{"t8", float64(1), 0, "cannot convert float64 to int64"},
		{"t9", "abc", 0, "cannot convert string to int64"},
		{"t10", []int{1, 2}, 0, "cannot convert slice to int64"},
		{"t11", map[string]int{"A": 1}, 0, "cannot convert map to int64"},
	}

	for _, test := range tests {
		l, err := ToInt(test.value)
		assert.Equal(t, test.result, l, test.tag)
		assertError(t, test.err, err, test.tag)
	}
}

func TestToUint(t *testing.T) {
	var a int
	var b uint

	tests := []struct {
		tag    string
		value  interface{}
		result uint64
		err    string
	}{
		{"t1", uint(1), 1, ""},
		{"t2", uint8(1), 1, ""},
		{"t3", uint16(1), 1, ""},
		{"t4", uint32(1), 1, ""},
		{"t5", uint64(1), 1, ""},
		{"t6", 1, 0, "cannot convert int to uint64"},
		{"t7", &a, 0, "cannot convert ptr to uint64"},
		{"t8", &b, 0, "cannot convert ptr to uint64"},
		{"t9", float64(1), 0, "cannot convert float64 to uint64"},
		{"t10", "abc", 0, "cannot convert string to uint64"},
		{"t11", []int{1, 2}, 0, "cannot convert slice to uint64"},
		{"t12", map[string]int{"A": 1}, 0, "cannot convert map to uint64"},
	}

	for _, test := range tests {
		l, err := ToUint(test.value)
		assert.Equal(t, test.result, l, test.tag)
		assertError(t, test.err, err, test.tag)
	}
}

func TestToFloat(t *testing.T) {
	var a int
	var b uint

	tests := []struct {
		tag    string
		value  interface{}
		result float64
		err    string
	}{
		{"t1", float32(1), 1, ""},
		{"t2", float64(1), 1, ""},
		{"t3", 1, 0, "cannot convert int to float64"},
		{"t4", uint(1), 0, "cannot convert uint to float64"},
		{"t5", &a, 0, "cannot convert ptr to float64"},
		{"t6", &b, 0, "cannot convert ptr to float64"},
		{"t7", "abc", 0, "cannot convert string to float64"},
		{"t8", []int{1, 2}, 0, "cannot convert slice to float64"},
		{"t9", map[string]int{"A": 1}, 0, "cannot convert map to float64"},
	}

	for _, test := range tests {
		l, err := ToFloat(test.value)
		assert.Equal(t, test.result, l, test.tag)
		assertError(t, test.err, err, test.tag)
	}
}

func TestIsEmpty(t *testing.T) {
	var s1 string
	var s2 = "a"
	var s3 *string
	s4 := struct{ A string }{}
	s5 := struct{ A string }{A: "a"}
	time1 := time.Now()
	var time2 time.Time
	tests := []struct {
		tag   string
		value interface{}
		empty bool
	}{
		// nil
		{"t0", nil, true},
		// string
		{"t1.1", "", true},
		{"t1.2", "1", false},
		{"t1.3", MyString(""), true},
		{"t1.4", MyString("1"), false},
		// slice
		{"t2.1", []byte(""), true},
		{"t2.2", []byte("1"), false},
		// map
		{"t3.1", map[string]int{}, true},
		{"t3.2", map[string]int{"a": 1}, false},
		// bool
		{"t4.1", false, true},
		{"t4.2", true, false},
		// int
		{"t5.1", 0, true},
		{"t5.2", int8(0), true},
		{"t5.3", int16(0), true},
		{"t5.4", int32(0), true},
		{"t5.5", int64(0), true},
		{"t5.6", 1, false},
		{"t5.7", int8(1), false},
		{"t5.8", int16(1), false},
		{"t5.9", int32(1), false},
		{"t5.10", int64(1), false},
		// uint
		{"t6.1", uint(0), true},
		{"t6.2", uint8(0), true},
		{"t6.3", uint16(0), true},
		{"t6.4", uint32(0), true},
		{"t6.5", uint64(0), true},
		{"t6.6", uint(1), false},
		{"t6.7", uint8(1), false},
		{"t6.8", uint16(1), false},
		{"t6.9", uint32(1), false},
		{"t6.10", uint64(1), false},
		// float
		{"t7.1", float32(0), true},
		{"t7.2", float64(0), true},
		{"t7.3", float32(1), false},
		{"t7.4", float64(1), false},
		// interface, ptr
		{"t8.1", &s1, true},
		{"t8.2", &s2, false},
		{"t8.3", s3, true},
		// struct
		{"t9.1", s4, false},
		{"t9.2", &s4, false},
		{"t9.3", s5, false},
		{"t9.4", &s5, false},
		// time.Time
		{"t10.1", time1, false},
		{"t10.2", &time1, false},
		{"t10.3", time2, true},
		{"t10.4", &time2, true},
	}

	for _, test := range tests {
		empty := IsEmpty(test.value)
		assert.Equal(t, test.empty, empty, test.tag)
	}
}

func TestIndirect(t *testing.T) {
	var a = 100
	var b *int
	var c *sql.NullInt64

	tests := []struct {
		tag    string
		value  interface{}
		result interface{}
		isNil  bool
	}{
		{"t1", 100, 100, false},
		{"t2", &a, 100, false},
		{"t3", b, nil, true},
		{"t4", nil, nil, true},
		{"t5", sql.NullInt64{Int64: 0, Valid: false}, nil, true},
		{"t6", sql.NullInt64{Int64: 1, Valid: false}, nil, true},
		{"t7", &sql.NullInt64{Int64: 0, Valid: false}, nil, true},
		{"t8", &sql.NullInt64{Int64: 1, Valid: false}, nil, true},
		{"t9", sql.NullInt64{Int64: 0, Valid: true}, int64(0), false},
		{"t10", sql.NullInt64{Int64: 1, Valid: true}, int64(1), false},
		{"t11", &sql.NullInt64{Int64: 0, Valid: true}, int64(0), false},
		{"t12", &sql.NullInt64{Int64: 1, Valid: true}, int64(1), false},
		{"t13", c, nil, true},
	}

	for _, test := range tests {
		result, isNil := Indirect(test.value)
		assert.Equal(t, test.result, result, test.tag)
		assert.Equal(t, test.isNil, isNil, test.tag)
	}
}

// derefDepthLimit pins maxDerefDepth. The limit is documented behavior, so the tests
// do not read it from the constant.
const derefDepthLimit = 32

// derefDepthMessage is the text of errDerefDepthExceeded.
const derefDepthMessage = "the value is nested more than 32 pointers, interfaces or driver.Valuer values deep"

// selfValuer is a driver.Valuer whose Value() returns itself instead of a primitive.
type selfValuer struct{ n int }

func (s selfValuer) Value() (driver.Value, error) { return s, nil }

// valuerA and valuerB are driver.Valuers whose Value() returns the other one.
type valuerA struct{}

func (valuerA) Value() (driver.Value, error) { return valuerB{}, nil }

type valuerB struct{}

func (valuerB) Value() (driver.Value, error) { return valuerA{}, nil }

// countingValuer counts its Value() calls and returns leaf.
type countingValuer struct {
	calls *int
	leaf  interface{}
}

func (c countingValuer) Value() (driver.Value, error) {
	*c.calls++
	return c.leaf, nil
}

type cyclicValue struct {
	name  string
	value interface{}
}

// cyclicPointerValues returns the two self-referential pointer shapes: an interface
// variable that holds a pointer to itself, and loopPtr pointing at itself.
func cyclicPointerValues() []cyclicValue {
	var x interface{}
	x = &x
	var p loopPtr
	p = &p
	return []cyclicValue{
		{"interface holding its own pointer", x},
		{"pointer type pointing at itself", p},
	}
}

// cyclicValuerValues returns the two cyclic driver.Valuer shapes.
func cyclicValuerValues() []cyclicValue {
	return []cyclicValue{
		{"valuer returning itself", selfValuer{n: 1}},
		{"valuers returning each other", valuerA{}},
	}
}

// derefRules are the rules that reach their value through Indirect. MultipleOf is not
// among them: it never dereferenced pointers and gives them a type error at any depth.
func derefRules() []struct {
	name string
	rule Rule
} {
	return []struct {
		name string
		rule Rule
	}{
		{"Nil", Nil},
		{"Empty", Empty},
		{"NotNil", NotNil},
		{"Required", Required},
		{"NilOrNotEmpty", NilOrNotEmpty},
		{"StringRule", NewStringRule(func(s string) bool { return true }, "invalid string")},
		{"Length", Length(1, 5)},
		{"RuneLength", RuneLength(1, 5)},
		{"In", In("a")},
		{"NotIn", NotIn("a")},
		{"Date", Date("2006-01-02")},
		{"Match", Match(regexp.MustCompile(`^[a-z]+$`))},
		{"Min", Min(1)},
		{"Max", Max(100)},
	}
}

// tooDeepValues are values that need more than derefDepthLimit dereferences: pointer
// chains of 33, 64 and 65 levels, and the self-referential pointers.
func tooDeepValues() []cyclicValue {
	return append([]cyclicValue{
		{"33 pointers to an empty string", pointerChain(33, "")},
		{"33 pointers to nil", pointerChain(33, nil)},
		{"64 pointers to an empty string", pointerChain(64, "")},
		{"65 pointers to an empty string", pointerChain(65, "")},
	}, cyclicPointerValues()...)
}

func TestIndirectStopsOnCyclicValues(t *testing.T) {
	for _, test := range append(cyclicPointerValues(), cyclicValuerValues()...) {
		t.Run(test.name, func(t *testing.T) {
			value, isNil, tooDeep := indirect(test.value)
			assert.False(t, isNil)
			assert.True(t, tooDeep)
			assertStoppedValue(t, value)
		})
	}
}

// pointerChain returns value behind depth more pointer levels, each one a pointer to the
// interface variable that holds the next level, so that reaching value takes depth
// dereferences.
func pointerChain(depth int, value interface{}) interface{} {
	for i := 0; i < depth; i++ {
		box := value
		value = &box
	}
	return value
}

// valuerChain is a driver.Valuer whose Value() returns the next link as a pointer, or the
// leaf from the last link. Every link costs two dereferences: the Value() call and the
// pointer it returns.
type valuerChain struct {
	links int
	leaf  interface{}
}

func (c valuerChain) Value() (driver.Value, error) {
	if c.links == 0 {
		return c.leaf, nil
	}
	return &valuerChain{links: c.links - 1, leaf: c.leaf}, nil
}

func TestIndirectDerefDepthLimit(t *testing.T) {
	n := derefDepthLimit

	tests := []struct {
		tag    string
		value  interface{}
		result interface{}
		isNil  bool
	}{
		// Exactly n dereferences are followed to the end, whatever they end in.
		{"pointers at the limit to a value", pointerChain(n, 100), 100, false},
		{"pointers at the limit to nil", pointerChain(n, nil), nil, true},
		{"pointers, then a Valuer yielding nil, at the limit", pointerChain(n-1, sql.NullInt64{}), nil, true},
		{"pointers, then a Valuer yielding a value, at the limit", pointerChain(n-1, sql.NullInt64{Int64: 1, Valid: true}), int64(1), false},
		// A valuerChain link is a Value() call and a pointer, so these end one dereference
		// short of the limit.
		{"valuers one short of the limit", valuerChain{links: n/2 - 1}, nil, true},
		{"valuers one short of the limit to a value", valuerChain{links: n/2 - 1, leaf: int64(1)}, int64(1), false},
		// Here the leaf pointer is the 32nd dereference: 15 links are 30, then one Value() call.
		{"valuers, then a pointer, at the limit", valuerChain{links: n/2 - 1, leaf: new(int)}, 0, false},
		{"a pointer, then valuers, at the limit", pointerChain(1, valuerChain{links: n/2 - 1}), nil, true},
		{"a pointer, then valuers to a value, at the limit", pointerChain(1, valuerChain{links: n/2 - 1, leaf: int64(1)}), int64(1), false},
	}
	for _, test := range tests {
		result, isNil := Indirect(test.value)
		assert.Equal(t, test.result, result, test.tag)
		assert.Equal(t, test.isNil, isNil, test.tag)

		result, isNil, tooDeep := indirect(test.value)
		assert.Equal(t, test.result, result, test.tag)
		assert.Equal(t, test.isNil, isNil, test.tag)
		assert.False(t, tooDeep, test.tag)
	}

	// One dereference more is not followed. What Indirect returns then is pinned by
	// TestIndirectReturnsTheValueItStopsAt; indirect reports it as too deep, and the two
	// agree on the value.
	for _, test := range []struct {
		tag   string
		value interface{}
	}{
		{"pointers past the limit to a value", pointerChain(n+1, 100)},
		{"pointers past the limit to nil", pointerChain(n+1, nil)},
		{"pointers at the limit, then a Valuer", pointerChain(n, sql.NullInt64{})},
		{"pointers at the limit, then a Valuer with a value", pointerChain(n, sql.NullInt64{Int64: 1, Valid: true})},
		{"valuers past the limit", valuerChain{links: n / 2}},
		{"valuers past the limit to a value", valuerChain{links: n / 2, leaf: int64(1)}},
		{"a pointer, then valuers and a leaf pointer, past the limit", pointerChain(1, valuerChain{links: n/2 - 1, leaf: new(int)})},
	} {
		result, isNil, tooDeep := indirect(test.value)
		assert.False(t, isNil, test.tag)
		assert.True(t, tooDeep, test.tag)
		assertStoppedValue(t, result)

		public, publicIsNil := Indirect(test.value)
		assert.Equal(t, result, public, test.tag)
		assert.Equal(t, isNil, publicIsNil, test.tag)
	}
}

// A Valuer behind exactly derefDepthLimit pointers would be the 33rd dereference: Value()
// is never called on it, whether it would return nil or a value.
func TestIndirectStopsBeforeCallingValueAtLimit(t *testing.T) {
	for _, leaf := range []interface{}{nil, int64(1)} {
		calls := 0
		value, isNil, tooDeep := indirect(pointerChain(derefDepthLimit, countingValuer{calls: &calls, leaf: leaf}))
		assertStoppedValue(t, value)
		assert.IsType(t, countingValuer{}, value, "leaf %v", leaf)
		assert.False(t, isNil, "leaf %v", leaf)
		assert.True(t, tooDeep, "leaf %v", leaf)
		assert.Equal(t, 0, calls, "leaf %v", leaf)

		// One pointer less, the call is the 32nd dereference: it is made once and used.
		calls = 0
		value, isNil = Indirect(pointerChain(derefDepthLimit-1, countingValuer{calls: &calls, leaf: leaf}))
		assert.Equal(t, 1, calls, "leaf %v", leaf)
		assert.Equal(t, leaf, value, "leaf %v", leaf)
		assert.Equal(t, leaf == nil, isNil, "leaf %v", leaf)
	}
}

// Every rule that reaches its value through Indirect reports the same internal error for
// a value beyond the limit, instead of a verdict about a value it could not see.
func TestRulesFailClosedBeyondDerefDepth(t *testing.T) {
	for _, v := range append(tooDeepValues(), cyclicValuerValues()...) {
		for _, r := range derefRules() {
			err := Validate(v.value, r.rule)
			assert.EqualError(t, err, derefDepthMessage, "%s, %s", v.name, r.name)
			assert.Equal(t, errDerefDepthExceeded, err, "%s, %s", v.name, r.name)
		}
	}
}

// Within the limit the rules see the value at the end of the chain, as they always did.
// This test passes on master too.
func TestRulesWithinDerefDepthLimit(t *testing.T) {
	for _, leaf := range []interface{}{nil, "", "abc", 0, 100, int64(5)} {
		for _, depth := range []int{derefDepthLimit - 1, derefDepthLimit} {
			for _, r := range derefRules() {
				expected := fmt.Sprint(Validate(leaf, r.rule))
				assert.Equal(t, expected, fmt.Sprint(Validate(pointerChain(depth, leaf), r.rule)), "%s, leaf %v, depth %d", r.name, leaf, depth)
			}
		}
	}
}

func TestIsEmptyStopsOnCyclicValues(t *testing.T) {
	for _, test := range cyclicPointerValues() {
		t.Run(test.name, func(t *testing.T) {
			assert.False(t, IsEmpty(test.value))
		})
	}
}

func TestIsEmptyDerefDepthLimit(t *testing.T) {
	n := derefDepthLimit

	tests := []struct {
		tag   string
		value interface{}
		empty bool
	}{
		// Exactly n pointer levels are followed to the end.
		{"empty string at the limit", pointerChain(n, ""), true},
		{"zero at the limit", pointerChain(n, 0), true},
		{"nil at the limit", pointerChain(n, nil), true},
		{"nil pointer at the limit", pointerChain(n, (*int)(nil)), true},
		{"non-empty string at the limit", pointerChain(n, "a"), false},
		// One level more is not: the value is reported as not empty.
		{"empty string past the limit", pointerChain(n+1, ""), false},
		{"nil past the limit", pointerChain(n+1, nil), false},
		{"nil pointer past the limit", pointerChain(n+1, (*int)(nil)), false},
	}
	for _, test := range tests {
		assert.Equal(t, test.empty, IsEmpty(test.value), test.tag)
	}
}

type emptyCheckerAddress struct {
	Street string
	City   string
}

func (a emptyCheckerAddress) IsEmpty() bool { return a == emptyCheckerAddress{} }

type emptyCheckerPtrReceiver struct{ A int }

func (p *emptyCheckerPtrReceiver) IsEmpty() bool { return true }

func TestEmptyChecker(t *testing.T) {
	assert.True(t, IsEmpty(emptyCheckerAddress{}))
	assert.True(t, IsEmpty(&emptyCheckerAddress{}))
	assert.False(t, IsEmpty(emptyCheckerAddress{City: "Berlin"}))

	assert.EqualError(t, Validate(emptyCheckerAddress{}, Required), "cannot be blank")
	assert.NoError(t, Validate(emptyCheckerAddress{City: "Berlin"}, Required))
	assert.NoError(t, Validate((*emptyCheckerAddress)(nil), NilOrNotEmpty))
	assert.EqualError(t, Validate(&emptyCheckerAddress{}, NilOrNotEmpty), "cannot be blank")
	assert.NoError(t, Validate(emptyCheckerAddress{}, Empty))
	assert.EqualError(t, Validate(emptyCheckerAddress{City: "Berlin"}, Empty), "must be blank")

	// A pointer-receiver method is not seen: IsEmpty gets the struct value.
	assert.False(t, IsEmpty(emptyCheckerPtrReceiver{}))
	// A struct without the method is never empty.
	assert.False(t, IsEmpty(struct{ A int }{}))
	assert.NoError(t, Validate(struct{ A int }{}, Required))
}
