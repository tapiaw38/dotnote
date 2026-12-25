package core

import "strings"

type Excerpt struct {
	From   int
	Before string
	After  string
}

func ProposalExcerpt(before, after string) Excerpt {
	a, b := strings.Split(before, "\n"), strings.Split(after, "\n")
	shortest := min(len(a), len(b))
	start := 0
	for start < shortest && a[start] == b[start] {
		start++
	}
	end := 0
	for end < shortest-start && a[len(a)-end-1] == b[len(b)-end-1] {
		end++
	}
	from := max(start-2, 0)
	skipped := max(0, end-2)
	finish := func(lines []string) string {
		stop := len(lines) - skipped
		if stop <= from {
			return ""
		}
		return strings.Join(lines[from:stop], "\n")
	}
	return Excerpt{From: from + 1, Before: finish(a), After: finish(b)}
}
