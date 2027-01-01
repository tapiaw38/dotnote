package synccodec

import (
	"reflect"
	"unicode/utf8"
)

func validStrings(value any) bool {
	return validStringValue(reflect.ValueOf(value), 0)
}

func validStringValue(value reflect.Value, depth int) bool {
	if depth > 100 {
		return false
	}
	if !value.IsValid() {
		return true
	}
	switch value.Kind() {
	case reflect.String:
		return utf8.ValidString(value.String())
	case reflect.Pointer, reflect.Interface:
		return value.IsNil() || validStringValue(value.Elem(), depth+1)
	case reflect.Struct:
		for i := 0; i < value.NumField(); i++ {
			if !validStringValue(value.Field(i), depth+1) {
				return false
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < value.Len(); i++ {
			if !validStringValue(value.Index(i), depth+1) {
				return false
			}
		}
	case reflect.Map:
		iterator := value.MapRange()
		for iterator.Next() {
			if !validStringValue(iterator.Key(), depth+1) || !validStringValue(iterator.Value(), depth+1) {
				return false
			}
		}
	}
	return true
}
