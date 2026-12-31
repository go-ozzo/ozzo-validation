package validation

import (
	"context"
	"errors"
	"fmt"
	"reflect"
)

var (
	// ErrNotMap is the error that the value being validated is not a map.
	ErrNotMap = errors.New("only a map can be validated")

	// ErrKeyWrongType is the error returned in case of an incorrect key type.
	ErrKeyWrongType = NewError("validation_key_wrong_type", "key not the correct type")

	// ErrKeyMissing is the error returned in case of a missing key.
	ErrKeyMissing = NewError("validation_key_missing", "required key is missing")

	// ErrKeyUnexpected is the error returned in case of an unexpected key.
	ErrKeyUnexpected = NewError("validation_key_unexpected", "key not expected")
)

type (
	// MapRule represents a rule set associated with a map.
	MapRule struct {
		keys           []*KeyRules
		allowExtraKeys bool
	}

	// KeyRules represents a rule set associated with a map key.
	KeyRules struct {
		key      interface{}
		optional bool
		rules    []Rule
	}
)

// Map returns a validation rule that checks the keys and values of a map.
// This rule should only be used for validating maps, or a validation error will be reported.
// Use Key() to specify map keys that need to be validated. Each Key() call specifies a single key which can
// be associated with multiple rules.
// For example,
//
//	validation.Map(
//	    validation.Key("Name", validation.Required),
//	    validation.Key("Value", validation.Required, validation.Length(5, 10)),
//	)
//
// A nil value is considered valid. Use the Required rule to make sure a map value is present.
func Map(keys ...*KeyRules) MapRule {
	return MapRule{keys: keys}
}

// DynamicMap returns a validation rule that checks the keys and values of a map.
// The map is allowed to have extra keys by default, compared to original `Map(...)` function that will return an error when unspecified key(s) existed in the map.
// This rule should only be used for validating maps, or a validation error will be reported.
// Use Key() to specify map keys that need to be validated. Each Key() call specifies a single key which can
// be associated with multiple rules.
// For example,
//
//	validation.DynamicMap(
//	    validation.Key("Name", validation.Required),
//	    validation.Key("Value", validation.Required, validation.Length(5, 10)),
//	)
//
// A nil value is considered valid. Use the Required rule to make sure a map value is present.
func DynamicMap(keys ...*KeyRules) MapRule {
	return MapRule{keys: keys, allowExtraKeys: true}
}

// AllowExtraKeys configures the rule to ignore extra keys.
func (r MapRule) AllowExtraKeys() MapRule {
	r.allowExtraKeys = true
	return r
}

// Validate checks if the given value is valid or not.
func (r MapRule) Validate(m interface{}) error {
	return r.ValidateWithContext(nil, m)
}

// mapRuleKey returns an assignable, comparable map key, or an invalid Value.
// A nil key becomes the zero value of kt when kt is a nilable key type
// (interface, pointer, channel or unsafe pointer), so it matches a nil key in the map.
func mapRuleKey(key interface{}, kt reflect.Type) reflect.Value {
	kv := reflect.ValueOf(key)
	if !kv.IsValid() {
		switch kt.Kind() {
		case reflect.Interface, reflect.Ptr, reflect.Chan, reflect.UnsafePointer:
			kv = reflect.Zero(kt)
		}
	}
	if !kv.IsValid() || !kv.Type().AssignableTo(kt) || !kv.Comparable() {
		return reflect.Value{}
	}
	return kv
}

// validateMapKey validates a single map key against its rules, returning the
// resulting error, or nil if the key is valid (or optional and missing).
func validateMapKey(ctx context.Context, value, kv reflect.Value, kr *KeyRules) error {
	vv := value.MapIndex(kv)
	if !vv.IsValid() {
		if kr.optional {
			return nil
		}
		return missingKeyError(kr.rules)
	}

	return validateWithOptionalContext(ctx, vv.Interface(), kr.rules...)
}

// missingKeyErrorer is implemented by the rules whose customized error replaces ErrKeyMissing
// when a required map key is missing. missingKeyError returns nil when the error was not customized.
type missingKeyErrorer interface {
	missingKeyError() error
}

// missingKeyError returns the error for a missing required map key. The key's rules are never
// called with a nil value: rules written for the key's type may not expect nil (#222). The first
// Required or NotNil rule with an error set by Error or ErrorObject provides the error (#134);
// otherwise it is ErrKeyMissing.
func missingKeyError(rules []Rule) error {
	for _, rule := range rules {
		if s, ok := rule.(skipRule); ok && s.skip {
			break
		}
		if r, ok := rule.(missingKeyErrorer); ok {
			if err := r.missingKeyError(); err != nil {
				return err
			}
		}
	}
	return ErrKeyMissing
}

// validateWithOptionalContext calls ValidateWithContext if ctx is set, or Validate otherwise.
func validateWithOptionalContext(ctx context.Context, value interface{}, rules ...Rule) error {
	if ctx == nil {
		return Validate(value, rules...)
	}
	return ValidateWithContext(ctx, value, rules...)
}

// ValidateWithContext checks if the given value is valid or not.
func (r MapRule) ValidateWithContext(ctx context.Context, m interface{}) error {
	value := reflect.ValueOf(m)
	if value.Kind() == reflect.Ptr {
		value = value.Elem()
	}
	if value.Kind() != reflect.Map {
		// must be a map
		return NewInternalError(ErrNotMap)
	}
	if value.IsNil() {
		// treat a nil map as valid
		return nil
	}

	errs := Errors{}
	kt := value.Type().Key()

	var extraKeys map[interface{}]bool
	if !r.allowExtraKeys {
		extraKeys = make(map[interface{}]bool, value.Len())
		for _, k := range value.MapKeys() {
			extraKeys[k.Interface()] = true
		}
	}

	for _, kr := range r.keys {
		kv := mapRuleKey(kr.key, kt)
		if !kv.IsValid() {
			errs[getErrorKeyName(kr.key)] = ErrKeyWrongType
			continue
		}
		err := validateMapKey(ctx, value, kv, kr)
		if err != nil {
			if ie, ok := err.(InternalError); ok && ie.InternalError() != nil {
				return err
			}
			errs[getErrorKeyName(kr.key)] = err
		}
		if !r.allowExtraKeys {
			delete(extraKeys, kv.Interface())
		}
	}

	if !r.allowExtraKeys {
		for key := range extraKeys {
			errs[getErrorKeyName(key)] = ErrKeyUnexpected
		}
	}

	if len(errs) > 0 {
		return errs
	}
	return nil
}

// Key specifies a map key and the corresponding validation rules.
//
// If the key is missing, ErrKeyMissing is reported and the rules are not called. A Required or NotNil
// rule among them whose message or error was customized with Error or ErrorObject reports its own
// error instead. A Required nested in When, or a change of the global ErrRequired, does not:
// the error stays ErrKeyMissing.
func Key(key interface{}, rules ...Rule) *KeyRules {
	return &KeyRules{
		key:   key,
		rules: rules,
	}
}

// OptionalKey specifies a map key and the corresponding validation rules.
// The rule will be ignored if the key is missing.
func OptionalKey(key interface{}, rules ...Rule) *KeyRules {
	return &KeyRules{
		key:      key,
		rules:    rules,
		optional: true,
	}
}

// Optional configures the rule to ignore the key if missing.
func (r *KeyRules) Optional() *KeyRules {
	r.optional = true
	return r
}

// getErrorKeyName returns the name that should be used to represent the validation error of a map key.
func getErrorKeyName(key interface{}) string {
	return fmt.Sprintf("%v", key)
}
