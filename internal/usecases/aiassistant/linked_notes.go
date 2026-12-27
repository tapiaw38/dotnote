package aiassistant

import (
	"context"
	"strings"
	"unicode/utf8"

	libraryRepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/usecases/aiassistant/engine"
	"dotnote/internal/usecases/library"
)

const (
	maxCollected    = 3
	maxSentLinks    = 20
	maxExcerptBytes = 1024
)

type linkedCollector struct {
	app   *appcontext.Context
	seen  map[string]bool
	found int
	emit  func(engine.LinkedNote)
}

func linkedNotes(contextFactory appcontext.Factory, input SuggestInput) engine.LinkedSource {
	return func(ctx context.Context, emit func(engine.LinkedNote)) {
		app := contextFactory()
		active := readableNote(ctx, app, input.NoteID)
		if active == nil {
			return
		}
		collector := &linkedCollector{app: app, seen: map[string]bool{strings.ToLower(active.ID): true}, emit: emit}
		linked := map[string]bool{}
		for _, text := range []string{active.Body, input.Before + input.After} {
			for _, link := range app.Integrations.Renderer.NoteLinks(text) {
				linked[link.TargetID] = true
			}
		}
		for _, id := range input.Links[:min(len(input.Links), maxSentLinks)] {
			if linked[strings.ToLower(id)] {
				collector.add(ctx, strings.ToLower(id))
			}
		}
		if collector.full(ctx) {
			return
		}
		backlinks, err := library.NewListBacklinksUsecase(contextFactory).Execute(ctx, library.ListBacklinksInput{NoteID: active.ID})
		if err != nil {
			return
		}
		for _, backlink := range backlinks.Data {
			collector.add(ctx, backlink.NoteID)
		}
	}
}

func (c *linkedCollector) full(ctx context.Context) bool {
	return c.found >= maxCollected || ctx.Err() != nil
}

func (c *linkedCollector) add(ctx context.Context, id string) {
	key := strings.ToLower(id)
	if c.full(ctx) || c.seen[key] {
		return
	}
	c.seen[key] = true
	note := readableNote(ctx, c.app, id)
	if note == nil {
		return
	}
	excerpt := excerptOf(note.Body)
	if excerpt == "" {
		return
	}
	c.found++
	c.emit(engine.LinkedNote{Title: note.Title, Excerpt: excerpt})
}

func readableNote(ctx context.Context, app *appcontext.Context, id string) *domain.Note {
	note, err := app.Repositories.Library.GetNote(ctx, libraryRepo.GetNoteFilterOptions{ID: id})
	if err != nil || note == nil || note.DeletedAt != nil {
		return nil
	}
	return note
}

func excerptOf(body string) string {
	var excerpt strings.Builder
	for word := range strings.FieldsSeq(body) {
		if excerpt.Len() >= maxExcerptBytes {
			break
		}
		if excerpt.Len() > 0 {
			excerpt.WriteByte(' ')
		}
		excerpt.WriteString(word)
	}
	text := excerpt.String()
	if len(text) <= maxExcerptBytes {
		return text
	}
	cut := maxExcerptBytes
	for cut > 0 && !utf8.RuneStart(text[cut]) {
		cut--
	}
	return text[:cut]
}
