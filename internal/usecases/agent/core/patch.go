package core

import (
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"strings"
	"unicode/utf16"
)

const (
	MaxBody    = 100_000
	patchLimit = 20
)

var (
	ErrPatchCount    = apperrors.NewApplicationError(mappings.AgentReplacementCountInvalidError, nil)
	ErrReplacement   = apperrors.NewApplicationError(mappings.AgentReplacementInvalidError, nil)
	ErrNoMatch       = apperrors.NewApplicationError(mappings.AgentMatchConflictError, nil)
	ErrTooLarge      = apperrors.NewApplicationError(mappings.AgentSizeInvalidError, nil)
	ErrNoChange      = apperrors.NewApplicationError(mappings.AgentNoChangeConflictError, nil)
	ErrTaskArguments = apperrors.NewApplicationError(mappings.AgentTaskArgumentsInvalidError, nil)
	ErrTaskLine      = apperrors.NewApplicationError(mappings.AgentTaskLineInvalidError, nil)
	ErrTaskSame      = apperrors.NewApplicationError(mappings.AgentTaskStateConflictError, nil)
)

type Edit struct {
	OldText string
	NewText string
}

func Len(s string) int {
	n := 0
	for _, r := range s {
		if r >= 0x10000 {
			n += len(utf16.Encode([]rune{r}))
		} else {
			n++
		}
	}
	return n
}

func ExactPatch(body string, edits []Edit) (string, error) {
	if len(edits) == 0 || len(edits) > patchLimit {
		return "", ErrPatchCount
	}
	if len(edits) == 1 && edits[0].OldText == "" && strings.TrimSpace(body) == "" {
		switch next := edits[0].NewText; {
		case Len(next) > MaxBody:
			return "", ErrTooLarge
		case next == body:
			return "", ErrNoChange
		default:
			return next, nil
		}
	}
	output := body
	for _, edit := range edits {
		if edit.OldText == "" || Len(edit.OldText) > MaxBody || Len(edit.NewText) > MaxBody {
			return "", ErrReplacement
		}
		start := strings.Index(output, edit.OldText)
		if start == -1 || strings.Contains(output[start+1:], edit.OldText) {
			return "", ErrNoMatch
		}
		output = output[:start] + edit.NewText + output[start+len(edit.OldText):]
		if Len(output) > MaxBody {
			return "", ErrTooLarge
		}
	}
	if output == body {
		return "", ErrNoChange
	}
	return output, nil
}
