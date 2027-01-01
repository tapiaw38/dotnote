//go:build !android && !ios

package wailsadapter

import (
	"strings"
	"sync"

	"dotnote/internal/adapters/cli"
	"dotnote/internal/platform/notelink"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type NoteLinkEvent struct {
	Link     string `json:"link"`
	Sequence uint64 `json:"sequence"`
}

type noteLinkQueue struct {
	mu       sync.Mutex
	ready    bool
	sequence uint64
	pending  *NoteLinkEvent
}

func (q *noteLinkQueue) push(link string) *NoteLinkEvent {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.sequence++
	event := &NoteLinkEvent{Link: link, Sequence: q.sequence}
	if !q.ready {
		q.pending = event
		return nil
	}
	return event
}

func (q *noteLinkQueue) take() *NoteLinkEvent {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.ready = true
	pending := q.pending
	q.pending = nil
	return pending
}

func (a *App) NoteLinksReady() *NoteLinkEvent { return a.noteLinks.take() }

func (a *App) receiveNoteLink(raw string) {
	link := cli.InvalidNoteLink
	if parsed, ok := notelink.Parse(raw); ok {
		link = parsed.String()
	}
	event := a.noteLinks.push(link)
	if event != nil && a.ctx != nil {
		runtime.EventsEmit(a.ctx, "note:open", event)
	}
}

func (a *App) receiveOpenArguments(args []string) {
	for _, arg := range args {
		if arg == cli.InvalidNoteLink || (len(arg) >= len("dotnote:") && strings.EqualFold(arg[:len("dotnote:")], "dotnote:")) {
			a.receiveNoteLink(arg)
		}
	}
}
