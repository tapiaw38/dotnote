package synctest

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"dotnote/internal/domain"
)

func TestIndependentRandomConvergence(t *testing.T) {
	for seed := int64(1); seed <= 300; seed++ {
		t.Run(fmt.Sprintf("seed-%d", seed), func(t *testing.T) { runSeed(t, seed) })
	}
}

func runSeed(t *testing.T, seed int64) {
	rng := rand.New(rand.NewSource(seed))
	server, peers := group(t, 2+int(seed%3))
	update(t, peers[0], func(l *domain.Library) {
		l.Notebooks = []domain.Notebook{{ID: "a", Name: "A"}, {ID: "b", Name: "B"}}
		l.Notes = []domain.Note{{ID: "keep", Title: "Keep", Body: "first\n\nsecond\n\nthird\n", Tags: []string{}, Status: domain.NoteStatusActive}}
	})
	settle(t, peers)
	written := []string{}
	operations := []string{"GetLibrary", "Changes", "Download", "Upload", "Commit"}
	for step := 0; step < 15; step++ {
		p := peers[rng.Intn(len(peers))]
		token := fmt.Sprintf("seed%dtoken%d", seed, step)
		kind := (step + int(seed)) % 18
		update(t, p, func(l *domain.Library) {
			note := l.NoteByID("keep")
			switch kind {
			case 0, 1, 2:
				if note != nil {
					anchor := []string{"first\n", "second\n", "third\n"}[kind]
					note.Body = strings.Replace(note.Body, anchor, anchor+token+"\n", 1)
					note.UpdatedAt++
					written = append(written, token)
				}
			case 3:
				if note != nil {
					note.Title = "Renamed " + token
				}
			case 4:
				if note != nil {
					note.Tags = append(note.Tags, token)
				}
			case 5:
				if note != nil {
					id := []string{"a", "b"}[rng.Intn(2)]
					note.NotebookID = &id
				}
			case 6:
				id := fmt.Sprintf("book-%d-%d", seed, step)
				l.Notebooks = append(l.Notebooks, domain.Notebook{ID: id, Name: token})
			case 7:
				if b := l.NotebookByID("a"); b != nil {
					b.Name = token
				}
			case 8:
				if b := l.NotebookByID("b"); b != nil {
					id := "a"
					b.ParentID = &id
				}
			case 9:
				id := fmt.Sprintf("temp-%d-%d", seed, step)
				l.Templates = append(l.Templates, domain.Template{ID: id, Title: token, Body: "body"})
			case 10:
				id := fmt.Sprintf("disposable-%d-%d", seed, step)
				stamp := float64(step + 1)
				l.Notes = append(l.Notes, domain.Note{ID: id, Title: token, Tags: []string{}, Status: domain.NoteStatusActive, DeletedAt: &stamp})
			case 11:
				for i := range l.Notes {
					if l.Notes[i].ID != "keep" && l.Notes[i].DeletedAt != nil {
						l.Notes[i].DeletedAt = nil
						break
					}
				}
			case 12:
				for i := range l.Notes {
					if l.Notes[i].ID != "keep" {
						stamp := float64(step + 1)
						l.Notes[i].DeletedAt = &stamp
						break
					}
				}
			case 13:
				for i := range l.Notes {
					if l.Notes[i].ID != "keep" {
						l.Notes = slices.Delete(l.Notes, i, i+1)
						break
					}
				}
			case 14:
				for i := range l.Notebooks {
					if l.Notebooks[i].ID != "a" && l.Notebooks[i].ID != "b" {
						l.Notebooks = slices.Delete(l.Notebooks, i, i+1)
						break
					}
				}
			case 15:
				if len(l.Templates) > 0 {
					l.Templates[0].Title = token
				}
			case 16:
				if len(l.Templates) > 0 {
					l.Templates = l.Templates[1:]
				}
			case 17:
				if note != nil {
					note.NotebookID = nil
				}
			}
		})
		cut := operations[rng.Intn(len(operations))]
		phase := []string{"before", "after"}[rng.Intn(2)]
		fired := false
		server.SetHook(func(_ context.Context, operation, when string) error {
			if operation == cut && when == phase && !fired {
				fired = true
				return errors.New("injected cut")
			}
			return nil
		})
		_ = p.engine.Sync(ctx)
		server.SetHook(nil)
		if rng.Intn(4) == 0 {
			p.restart()
		}
	}
	settle(t, peers)
	assertConverged(t, peers)
	var text strings.Builder
	for _, p := range peers {
		for _, note := range snapshot(t, p).Notes {
			text.WriteString(note.Body)
			for _, revision := range note.Revisions {
				text.WriteString(revision.Body)
			}
		}
	}
	for _, token := range written {
		if !strings.Contains(text.String(), token) {
			t.Fatalf("seed %d lost %s", seed, token)
		}
	}
}

func assertConverged(t *testing.T, peers []*peer) {
	t.Helper()
	first := snapshot(t, peers[0])
	for i, p := range peers {
		pending, err := p.repo.ListSyncPending(ctx)
		if err != nil || len(pending) != 0 {
			t.Fatalf("peer %d pending %d: %v", i, len(pending), err)
		}
		other := snapshot(t, p)
		if len(first.Notes) != len(other.Notes) || len(first.Notebooks) != len(other.Notebooks) || len(first.Templates) != len(other.Templates) {
			t.Fatalf("peer %d library counts differ", i)
		}
		for _, n := range first.Notes {
			found := other.NoteByID(n.ID)
			if found == nil || !domain.SyncNoteEqual(n, *found) {
				t.Fatalf("peer %d note %s differs", i, n.ID)
			}
		}
		for _, b := range first.Notebooks {
			found := other.NotebookByID(b.ID)
			if found == nil || !domain.SyncNotebookEqual(b, *found) {
				t.Fatalf("peer %d notebook %s differs", i, b.ID)
			}
		}
		for _, template := range first.Templates {
			index := slices.IndexFunc(other.Templates, func(v domain.Template) bool { return v.ID == template.ID })
			if index < 0 || !domain.SyncTemplateEqual(template, other.Templates[index]) {
				t.Fatalf("peer %d template %s differs", i, template.ID)
			}
		}
	}
}
