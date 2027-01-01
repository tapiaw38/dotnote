package mobile

import (
	"encoding/json"
	"reflect"
	"strings"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

var blocked = map[string]bool{
	"AttachmentAPI.PickAttachment": true,
	"AttachmentAPI.SaveAttachment": true,
	"AttachmentAPI.AttachFile":     true,
}

func (c *Core) Call(method string, request string) (response string) {
	defer func() {
		if recover() != nil {
			response = errorJSON(mappings.MobileCallInternalError)
		}
	}()
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.closed || c.session == nil {
		return errorJSON(mappings.MobileCoreClosedError)
	}
	return c.dispatch(method, request)
}

func (c *Core) dispatch(method string, request string) string {
	apiName, methodName, ok := strings.Cut(method, ".")
	if !ok || blocked[method] {
		return errorJSON(mappings.MobileMethodNotFoundError)
	}
	if apiName == "App" && methodName != "ProfilePath" {
		return errorJSON(mappings.MobileMethodNotFoundError)
	}
	target, ok := c.targets[apiName]
	if !ok {
		return errorJSON(mappings.MobileMethodNotFoundError)
	}
	fn := reflect.ValueOf(target).MethodByName(methodName)
	if !fn.IsValid() {
		return errorJSON(mappings.MobileMethodNotFoundError)
	}
	args, err := decodeArgs(fn.Type(), request)
	if err != nil {
		return errorJSON(mappings.MobileRequestInvalidError)
	}
	return encodeResult(fn.Call(args))
}

func decodeArgs(method reflect.Type, request string) ([]reflect.Value, error) {
	var raw []json.RawMessage
	if err := json.Unmarshal([]byte(request), &raw); err != nil {
		return nil, err
	}
	if len(raw) != method.NumIn() {
		return nil, errArgumentCount
	}
	args := make([]reflect.Value, len(raw))
	for i, item := range raw {
		value := reflect.New(method.In(i))
		if err := json.Unmarshal(item, value.Interface()); err != nil {
			return nil, err
		}
		args[i] = value.Elem()
	}
	return args, nil
}

func encodeResult(results []reflect.Value) string {
	if len(results) == 0 {
		return `{"data":null}`
	}
	last := results[len(results)-1]
	if last.IsValid() && last.Type().Implements(errorType) && !last.IsNil() {
		return callError(last.Interface().(error))
	}
	if len(results) == 1 && results[0].Type().Implements(errorType) {
		return `{"data":null}`
	}
	encoded, err := json.Marshal(results[0].Interface())
	if err != nil {
		return errorJSON(mappings.MobileCallInternalError)
	}
	return `{"data":` + string(encoded) + `}`
}

func callError(err error) string {
	if err == nil {
		return errorJSON(mappings.MobileCallInternalError)
	}
	text := err.Error()
	if json.Valid([]byte(text)) && strings.Contains(text, `"code"`) {
		return text
	}
	return errorJSON(mappings.MobileCallInternalError)
}

func errorJSON(details mappings.ErrorDetails) string {
	encoded, err := json.Marshal(apperrors.NewApplicationError(details, nil))
	if err != nil {
		return `{"code":"mobile:call:internal","message":"The request could not be completed."}`
	}
	return string(encoded)
}

var errorType = reflect.TypeOf((*error)(nil)).Elem()

var errArgumentCount = errorString("argument count")

type errorString string

func (e errorString) Error() string { return string(e) }
