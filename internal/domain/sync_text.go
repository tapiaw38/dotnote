package domain

import (
	"slices"
	"strings"
)

const SyncDiffMaxChangedBytes256KiB = 256 << 10
const SyncDiffMaxMatrixCellsOneMillion = 1_000_000
const SyncDiffMaxLines65536 = 65536

type syncTextEdit struct {
	start int
	end   int
	lines []string
}

func MergeSyncText(base, local, remote string) (string, bool) {
	switch {
	case local == remote:
		return local, true
	case base == local:
		return remote, true
	case base == remote:
		return local, true
	}
	if strings.Count(base, "\n") > SyncDiffMaxLines65536 || strings.Count(local, "\n") > SyncDiffMaxLines65536 || strings.Count(remote, "\n") > SyncDiffMaxLines65536 {
		return remote, false
	}
	baseLines := syncLines(base)
	localLines := syncLines(local)
	remoteLines := syncLines(remote)
	localEdits, ok := syncDiff(baseLines, localLines)
	if !ok {
		return remote, false
	}
	remoteEdits, ok := syncDiff(baseLines, remoteLines)
	if !ok {
		return remote, false
	}
	merged := make([]syncTextEdit, 0, len(localEdits)+len(remoteEdits))
	for _, edit := range localEdits {
		merged = append(merged, edit)
	}
	for _, edit := range remoteEdits {
		duplicate := false
		for _, existing := range localEdits {
			if existing.start == edit.start && existing.end == edit.end && slices.Equal(existing.lines, edit.lines) {
				duplicate = true
				break
			}
			if syncEditsTouch(existing, edit) {
				return remote, false
			}
		}
		if !duplicate {
			merged = append(merged, edit)
		}
	}
	slices.SortFunc(merged, func(a, b syncTextEdit) int { return a.start - b.start })
	var result strings.Builder
	position := 0
	for _, edit := range merged {
		for _, line := range baseLines[position:edit.start] {
			result.WriteString(line)
		}
		for _, line := range edit.lines {
			result.WriteString(line)
		}
		position = edit.end
	}
	for _, line := range baseLines[position:] {
		result.WriteString(line)
	}
	return result.String(), true
}

func syncLines(text string) []string {
	if text == "" {
		return nil
	}
	lines := strings.SplitAfter(text, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func syncEditsTouch(a, b syncTextEdit) bool {
	return a.start <= b.end && b.start <= a.end
}
