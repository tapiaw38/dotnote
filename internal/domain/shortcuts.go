package domain

import (
	"maps"
	"regexp"
	"slices"
	"strings"
)

const (
	ShortcutContextGlobal   ShortcutContext = "global"
	ShortcutContextEditor   ShortcutContext = "editor"
	ShortcutContextNoteList ShortcutContext = "noteList"
)

var (
	shortcutDefaults  = map[string]string{"newNote": "Ctrl+N", "templates": "Ctrl+T", "quick": "Ctrl+K", "settings": "Ctrl+,", "preview": "Ctrl+E", "split": "Ctrl+P", "sidebar": "Ctrl+/", "focus": "Ctrl+Shift+D", "search": "Ctrl+F", "selectNextOccurrence": "Ctrl+Shift+J", "selectAllOccurrences": "Ctrl+Shift+L", "reviewProposals": "Ctrl+Shift+A", "goToNotebook": ""}
	optionalShortcuts = map[string]bool{"selectNextOccurrence": true, "selectAllOccurrences": true, "reviewProposals": true, "goToNotebook": true}
	editorShortcuts   = map[string]bool{"selectNextOccurrence": true, "selectAllOccurrences": true}
	shortcutPattern   = regexp.MustCompile(`(?i)^ctrl\s*\+\s*(?:(shift)\s*\+\s*)?([a-z,/])$`)
	reservedShortcuts = map[string]bool{"Ctrl+A": true, "Ctrl+B": true, "Ctrl+C": true, "Ctrl+I": true, "Ctrl+V": true, "Ctrl+X": true, "Ctrl+Y": true, "Ctrl+Z": true, "Ctrl+Shift+Z": true, "Ctrl+Q": true, "Ctrl+W": true}
)

type (
	ShortcutContext string

	ShortcutBinding struct {
		Context ShortcutContext
		Keys    string
	}
)

func (c ShortcutContext) Valid() bool {
	return c == ShortcutContextGlobal || c == ShortcutContextEditor || c == ShortcutContextNoteList
}

func (b ShortcutBinding) Normalize() (ShortcutBinding, bool) {
	ctx := b.Context
	if ctx == "" {
		ctx = ShortcutContextGlobal
	}
	if !ctx.Valid() {
		return ShortcutBinding{}, false
	}
	if strings.TrimSpace(b.Keys) == "" {
		return ShortcutBinding{Context: ctx}, true
	}
	normalizedKeys := b.Keys
	for strings.Contains(normalizedKeys, " +") || strings.Contains(normalizedKeys, "+ ") {
		normalizedKeys = strings.ReplaceAll(normalizedKeys, " +", "+")
		normalizedKeys = strings.ReplaceAll(normalizedKeys, "+ ", "+")
	}
	parts := strings.Fields(normalizedKeys)
	if len(parts) == 0 || len(parts) > 3 {
		return ShortcutBinding{}, false
	}
	normalized := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		value := normalizeSingleShortcut(part)
		if value == "" && len(part) == 1 && strings.ContainsRune("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz/,", rune(part[0])) {
			value = strings.ToUpper(part)
		}
		if value == "" {
			return ShortcutBinding{}, false
		}
		normalized = append(normalized, value)
	}
	return ShortcutBinding{Context: ctx, Keys: strings.Join(normalized, " ")}, true
}

func (b ShortcutBinding) CompactGlobalSingle() (string, bool) {
	normalized, ok := b.Normalize()
	if !ok || normalized.Context != ShortcutContextGlobal {
		return "", false
	}
	collapsed := strings.ReplaceAll(strings.ReplaceAll(normalized.Keys, " +", "+"), "+ ", "+")
	if len(strings.Fields(collapsed)) != 1 {
		return "", false
	}
	return normalized.Keys, true
}

func defaultShortcutBindings() map[string]ShortcutBinding {
	shortcuts := make(map[string]ShortcutBinding, len(shortcutDefaults))
	for k := range shortcutDefaults {
		shortcuts[k] = defaultShortcutBinding(k)
	}
	return shortcuts
}

func defaultShortcutBinding(name string) ShortcutBinding {
	context := ShortcutContextGlobal
	if editorShortcuts[name] {
		context = ShortcutContextEditor
	}
	return ShortcutBinding{Context: context, Keys: normalizeSingleShortcut(shortcutDefaults[name])}
}

func IsOptionalShortcut(name string) bool { return optionalShortcuts[name] }

func anyShortcut(string) bool { return true }

func CompleteShortcuts(saved map[string]ShortcutBinding) map[string]ShortcutBinding {
	complete := maps.Clone(saved)
	for _, name := range slices.Sorted(maps.Keys(shortcutDefaults)) {
		if _, exists := saved[name]; exists {
			continue
		}
		binding := defaultShortcutBinding(name)
		if shortcutTaken(saved, binding.Keys) {
			binding.Keys = ""
		}
		complete[name] = binding
	}
	return complete
}

func shortcutTaken(bindings map[string]ShortcutBinding, keys string) bool {
	for _, binding := range bindings {
		normalized, ok := binding.Normalize()
		if ok && (normalized.Keys == keys || strings.HasPrefix(normalized.Keys, keys+" ")) {
			return true
		}
	}
	return false
}

func validateShortcutMap(candidate map[string]ShortcutBinding, mayBeEmpty func(string) bool) (map[string]ShortcutBinding, bool) {
	if len(candidate) == 0 {
		return nil, false
	}
	names := slices.Sorted(maps.Keys(shortcutDefaults))
	next := make(map[string]ShortcutBinding, len(names))
	seen := make(map[string]bool, len(names))
	for _, key := range names {
		raw, exists := candidate[key]
		if !exists {
			return nil, false
		}
		binding, ok := raw.Normalize()
		if !ok || (binding.Keys == "" && !mayBeEmpty(key)) {
			return nil, false
		}
		conflict := string(binding.Context) + "|" + binding.Keys
		if binding.Keys != "" && seen[conflict] {
			return nil, false
		}
		seen[conflict] = true
		next[key] = binding
	}
	return next, true
}

func normalizeShortcutMap(candidate map[string]ShortcutBinding) map[string]ShortcutBinding {
	if len(candidate) == 0 {
		return defaultShortcutBindings()
	}
	validated, ok := validateShortcutMap(CompleteShortcuts(candidate), anyShortcut)
	if !ok {
		return defaultShortcutBindings()
	}
	return validated
}

func normalizeSingleShortcut(value string) string {
	m := shortcutPattern.FindStringSubmatch(strings.TrimSpace(value))
	if m == nil {
		return ""
	}
	key := strings.ToUpper(m[2])
	if m[1] != "" && (len(key) != 1 || key < "A" || key > "Z") {
		return ""
	}
	normalized := "Ctrl+"
	if m[1] != "" {
		normalized += "Shift+"
	}
	normalized += key
	if reservedShortcuts[normalized] {
		return ""
	}
	return normalized
}
