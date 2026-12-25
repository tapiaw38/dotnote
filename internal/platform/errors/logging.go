package errors

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strings"
)

func (e *applicationError) Log(context.Context) {
	line := fmt.Sprintf("error code=%s", e.details.Code)
	if e.cause != nil {
		line += fmt.Sprintf(" cause=%q", e.cause.Error())
	}
	log.Printf("%s%s", line, formatFields(e.extraFields))
}

func formatFields(fields map[string]any) string {
	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var builder strings.Builder
	for _, key := range keys {
		fmt.Fprintf(&builder, " %s=%v", key, fields[key])
	}
	return builder.String()
}
