package engine_test

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"dotnote/internal/adapters/integrations/synccloud/memory"
	"dotnote/internal/domain"
)

func TestRandomSeedsConverge(t *testing.T) {
	for seed := int64(1); seed <= 200; seed++ {
		seed := seed
		t.Run(fmt.Sprintf("%d", seed), func(t *testing.T) {
			runSeed(t, seed)
		})
	}
}

func runSeed(t *testing.T, seed int64) {
	rng := rand.New(rand.NewSource(seed))
	count := 2
	if seed%2 == 0 {
		count = 3
	}
	server := memory.NewServer(0)
	items := make([]*profile, count)
	client := itemsClient(server)
	for i := range items {
		items[i] = openProfile(t, client)
	}
	activate(t, items, server)
	written := []string{}
	ops := []string{"GetLibrary", "Changes", "Download", "Upload", "Commit"}
	for step := 0; step < 12; step++ {
		who := items[rng.Intn(len(items))]
		token := fmt.Sprintf("s%d-%d", seed, step)
		written = append(written, token)
		noteID := fmt.Sprintf("r%d", step%3)
		if libraryOf(t, who.repo).NoteByID(noteID) == nil {
			addNote(t, who.repo, noteID, token, token, nil)
		} else {
			current := libraryOf(t, who.repo).NoteByID(noteID).Body
			editNote(t, who.repo, noteID, current+"\n"+token)
		}
		operation := ops[rng.Intn(len(ops))]
		phase := "before"
		if rng.Intn(2) == 0 {
			phase = "after"
		}
		var fired bool
		server.SetHook(func(_ context.Context, current, when string) error {
			if current == "Upload" && when == "after" && rng.Intn(3) == 0 {
				current := libraryOf(t, who.repo).NoteByID(noteID).Body
				editNote(t, who.repo, noteID, current+"\n"+token+"-during")
				written = append(written, token+"-during")
			}
			if current == operation && when == phase && !fired {
				fired = true
				return errors.New("injected")
			}
			return nil
		})
		_ = who.engine.Sync(context.Background())
		server.SetHook(nil)
		if rng.Intn(4) == 0 {
			who.restart()
		}
	}
	server.SetHook(nil)
	for round := 0; round < 12; round++ {
		for _, item := range items {
			_ = item.engine.Sync(context.Background())
		}
	}
	sameLibraries(t, items...)
	for _, item := range items {
		if pendingCount(t, item.repo) != 0 {
			t.Fatalf("pending %d", pendingCount(t, item.repo))
		}
	}
	blob := collectText(libraryOf(t, items[0].repo))
	for _, token := range written {
		if !strings.Contains(blob, token) {
			t.Fatalf("lost %s", token)
		}
	}
}

func collectText(lib *domain.Library) string {
	var b strings.Builder
	for _, note := range lib.Notes {
		b.WriteString(note.Title)
		b.WriteString(note.Body)
		for _, rev := range note.Revisions {
			b.WriteString(rev.Title)
			b.WriteString(rev.Body)
		}
	}
	return b.String()
}
