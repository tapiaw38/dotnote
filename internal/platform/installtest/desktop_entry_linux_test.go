package installtest

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func launcherCommand(t *testing.T, entry, uri string) []string {
	t.Helper()
	var values []string
	for _, line := range strings.Split(entry, "\n") {
		if value, found := strings.CutPrefix(line, "Exec="); found {
			values = append(values, value)
		}
	}
	require.Len(t, values, 1)
	arguments, valid := splitExec(unescapeDesktopString(t, values[0]))
	require.True(t, valid, values[0])
	for i, argument := range arguments {
		if argument == "%u" {
			arguments[i] = uri
			continue
		}
		require.NotContains(t, strings.ReplaceAll(argument, "%%", ""), "%")
		arguments[i] = strings.ReplaceAll(argument, "%%", "%")
	}
	return arguments
}

func unescapeDesktopString(t *testing.T, value string) string {
	t.Helper()
	escapes := map[byte]byte{'s': ' ', 'n': '\n', 't': '\t', 'r': '\r', '\\': '\\'}
	var result strings.Builder
	for i := 0; i < len(value); i++ {
		if value[i] != '\\' {
			result.WriteByte(value[i])
			continue
		}
		i++
		require.Less(t, i, len(value), "dangling escape in %q", value)
		character, known := escapes[value[i]]
		require.True(t, known, "invalid escape in %q", value)
		result.WriteByte(character)
	}
	return result.String()
}

func splitExec(value string) ([]string, bool) {
	var arguments []string
	for value = strings.TrimLeft(value, " "); value != ""; value = strings.TrimLeft(value, " ") {
		if value[0] != '"' {
			argument, rest, _ := strings.Cut(value, " ")
			if strings.ContainsAny(argument, "\t\n\"'\\><~|&;$*?#()`") {
				return nil, false
			}
			arguments, value = append(arguments, argument), rest
			continue
		}
		argument, rest, closed := cutQuoted(value[1:])
		if !closed || rest != "" && rest[0] != ' ' {
			return nil, false
		}
		arguments, value = append(arguments, argument), rest
	}
	return arguments, true
}

func cutQuoted(value string) (string, string, bool) {
	var argument strings.Builder
	for i := 0; i < len(value); i++ {
		switch value[i] {
		case '"':
			return argument.String(), value[i+1:], true
		case '$', '`':
			return "", "", false
		case '\\':
			i++
			if i == len(value) || !strings.ContainsRune("\"`$\\", rune(value[i])) {
				return "", "", false
			}
		}
		argument.WriteByte(value[i])
	}
	return "", "", false
}

func TestSplitExecRejectsUnquotedReservedCharacters(t *testing.T) {
	for _, value := range []string{`/home/a\ b/dotnote %u`, `"/home/a`, `"/home/a"b`, `"/home/$a"`, `/home/$a`} {
		_, valid := splitExec(value)
		require.False(t, valid, value)
	}
}
