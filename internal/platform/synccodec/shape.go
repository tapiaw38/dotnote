package synccodec

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
)

func validateShape(raw []byte, value any) error {
	return validateShapeType(raw, reflect.TypeOf(value))
}

func validateShapeType(raw []byte, typ reflect.Type) error {
	if typ.Kind() == reflect.Pointer {
		if bytes.Equal(raw, []byte("null")) {
			return nil
		}
		return validateShapeType(raw, typ.Elem())
	}
	if typ == reflect.TypeOf(json.RawMessage{}) {
		return nil
	}
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		if typ.Kind() == reflect.Map || typ.Kind() == reflect.Slice || typ.Kind() == reflect.Interface {
			return nil
		}
		return ErrInvalid
	}
	if typ.Kind() != reflect.Struct {
		return nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil || len(fields) != typ.NumField() {
		return ErrInvalid
	}
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		name := strings.Split(field.Tag.Get("json"), ",")[0]
		content, ok := fields[name]
		if !ok {
			return ErrInvalid
		}
		if err := validateShapeType(content, field.Type); err != nil {
			return err
		}
	}
	return nil
}
