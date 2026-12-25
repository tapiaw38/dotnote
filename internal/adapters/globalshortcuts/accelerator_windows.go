package globalshortcuts

import (
	"strconv"
	"strings"
)

const (
	modifierAlt     uint32 = 0x1
	modifierControl uint32 = 0x2
	modifierShift   uint32 = 0x4
	modifierWindows uint32 = 0x8
)

type hotkey struct{ modifiers, key uint32 }

var modifierNames = map[string]uint32{
	"alt":     modifierAlt,
	"ctrl":    modifierControl,
	"control": modifierControl,
	"primary": modifierControl,
	"shift":   modifierShift,
	"super":   modifierWindows,
	"meta":    modifierWindows,
	"win":     modifierWindows,
}

var namedKeys = map[string]uint32{
	"backspace": 0x08,
	"tab":       0x09,
	"return":    0x0D,
	"enter":     0x0D,
	"escape":    0x1B,
	"space":     0x20,
	"page_up":   0x21,
	"page_down": 0x22,
	"end":       0x23,
	"home":      0x24,
	"left":      0x25,
	"up":        0x26,
	"right":     0x27,
	"down":      0x28,
	"insert":    0x2D,
	"delete":    0x2E,
	"semicolon": 0xBA,
	"plus":      0xBB,
	"equal":     0xBB,
	"comma":     0xBC,
	"minus":     0xBD,
	"period":    0xBE,
	"slash":     0xBF,
	"grave":     0xC0,
}

func parseAccelerator(value string) (hotkey, bool) {
	rest := strings.ToLower(strings.TrimSpace(value))
	parsed := hotkey{}
	for strings.HasPrefix(rest, "<") {
		name, after, closed := strings.Cut(rest[1:], ">")
		modifier, known := modifierNames[name]
		if !closed || !known {
			return hotkey{}, false
		}
		parsed.modifiers |= modifier
		rest = after
	}
	key, ok := virtualKey(rest)
	parsed.key = key
	return parsed, ok && parsed.modifiers != 0
}

func virtualKey(name string) (uint32, bool) {
	if len(name) == 1 && (name[0] >= 'a' && name[0] <= 'z' || name[0] >= '0' && name[0] <= '9') {
		return uint32(strings.ToUpper(name)[0]), true
	}
	if number, found := strings.CutPrefix(name, "f"); found {
		if n, err := strconv.Atoi(number); err == nil && n >= 1 && n <= 24 {
			return uint32(0x70 + n - 1), true
		}
	}
	key, ok := namedKeys[name]
	return key, ok
}
