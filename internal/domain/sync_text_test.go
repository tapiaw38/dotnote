package domain

import (
	"strings"
	"testing"
	"time"
)

func TestMergeSyncText(t *testing.T) {
	tests := map[string]struct {
		base, local, remote, want string
		ok                        bool
	}{
		"separate unicode CRLF": {"uno\r\ndos\r\ntres\r\n四", "UNO\r\ndos\r\ntres\r\n四", "uno\r\ndos\r\ntres\r\n四!", "UNO\r\ndos\r\ntres\r\n四!", true},
		"adjacent":              {"a\nb\nc\n", "A\nb\nc\n", "a\nB\nc\n", "a\nB\nc\n", false},
		"same line":             {"a\n", "x\n", "y\n", "y\n", false},
		"same changes":          {"a", "b", "b", "b", true},
		"empty":                 {"", "", "hello", "hello", true},
		"no newline":            {"a\nb\nc", "A\nb\nc", "a\nb\nC", "A\nb\nC", true},
		"insert adjacent":       {"a\nb\n", "a\nx\nb\n", "a\nB\n", "a\nB\n", false},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			result, ok := MergeSyncText(test.base, test.local, test.remote)
			if result != test.want || ok != test.ok {
				t.Fatalf("got %q, %v; want %q, %v", result, ok, test.want, test.ok)
			}
		})
	}
}

func TestMergeSyncTextLargeRewrite(t *testing.T) {
	base := strings.Repeat("a", MaxNoteBytes)
	local := strings.Repeat("b", MaxNoteBytes)
	remote := strings.Repeat("c", MaxNoteBytes)
	started := time.Now()
	_, ok := MergeSyncText(base, local, remote)
	if ok || time.Since(started) > 2*time.Second {
		t.Fatalf("ok=%v duration=%v", ok, time.Since(started))
	}
}

func FuzzMergeSyncText(f *testing.F) {
	f.Add("a\nb", "changed\nb", "a\nchanged")
	f.Add("", "é\r\n", "世界")
	f.Fuzz(func(t *testing.T, base, local, remote string) {
		_, _ = MergeSyncText(base, local, remote)
		if got, ok := MergeSyncText(base, base, remote); !ok || got != remote {
			t.Fatalf("base=local failed")
		}
		if got, ok := MergeSyncText(base, local, base); !ok || got != local {
			t.Fatalf("base=remote failed")
		}
		if got, ok := MergeSyncText(base, local, local); !ok || got != local {
			t.Fatalf("local=remote failed")
		}
	})
}
