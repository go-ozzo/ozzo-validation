package validation

import (
	"maps"
	"reflect"
	"sync"
	"sync/atomic"
)

type fieldCacheEntry struct {
	field  reflect.StructField
	offset uintptr
}

var (
	fieldCacheMu sync.Mutex
	// Published maps are immutable. Only cache misses take the writer lock.
	fieldCache atomic.Pointer[map[reflect.Type][]fieldCacheEntry]
)

func loadFieldCache() map[reflect.Type][]fieldCacheEntry {
	if snapshot := fieldCache.Load(); snapshot != nil {
		return *snapshot
	}
	return nil
}

func getFieldEntries(structType reflect.Type) []fieldCacheEntry {
	if entries, ok := loadFieldCache()[structType]; ok {
		return entries
	}

	fieldCacheMu.Lock()
	defer fieldCacheMu.Unlock()

	cache := loadFieldCache()
	if entries, ok := cache[structType]; ok {
		return entries
	}

	entries := buildFieldEntries(structType, 0)
	next := make(map[reflect.Type][]fieldCacheEntry, len(cache)+1)
	maps.Copy(next, cache)
	next[structType] = entries
	fieldCache.Store(&next)
	return entries
}

func buildFieldEntries(structType reflect.Type, baseOffset uintptr) []fieldCacheEntry {
	var entries []fieldCacheEntry
	for i := 0; i < structType.NumField(); i++ {
		sf := structType.Field(i)
		entries = append(entries, fieldCacheEntry{
			field:  sf,
			offset: baseOffset + sf.Offset,
		})
		if sf.Anonymous && sf.Type.Kind() == reflect.Struct {
			entries = append(entries, buildFieldEntries(sf.Type, baseOffset+sf.Offset)...)
		}
	}
	return entries
}

func findStructFieldCached(structValue reflect.Value, fieldValue reflect.Value) *reflect.StructField {
	fieldPtr := fieldValue.Pointer()
	structPtr := structValue.UnsafeAddr()
	fieldOffset := fieldPtr - structPtr

	entries := getFieldEntries(structValue.Type())

	for i := range entries {
		if entries[i].offset == fieldOffset && entries[i].field.Type == fieldValue.Elem().Type() {
			return &entries[i].field
		}
	}

	return nil
}
