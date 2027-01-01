package memory

import (
	"context"
	"errors"
	"sync"
	"testing"

	"dotnote/internal/adapters/integrations/synccloud"
)

func TestSharedServerCASLostResponseAndSuperseded(t *testing.T) {
	ctx := context.Background()
	server := NewServer(100)
	a, b := server.Client(), server.Client()
	if _, err := a.CreateLibrary(ctx, synccloud.Library{LibraryID: "lib"}); err != nil {
		t.Fatal(err)
	}
	if err := a.Upload(ctx, "lib", []synccloud.Object{{ID: "o1", Data: []byte("one")}, {ID: "o2", Data: []byte("two")}}); err != nil {
		t.Fatal(err)
	}
	lost := errors.New("response lost")
	server.SetHook(func(_ context.Context, operation, phase string) error {
		if operation == "Commit" && phase == "after" {
			return lost
		}
		return nil
	})
	change := synccloud.Change{EntityID: "e", ObjectID: "o1"}
	if _, err := a.Commit(ctx, "lib", []synccloud.Change{change}); !errors.Is(err, lost) {
		t.Fatal(err)
	}
	server.SetHook(nil)
	result, err := b.Commit(ctx, "lib", []synccloud.Change{change})
	if err != nil || len(result) != 1 || result[0].Status != "conflict" || result[0].ObjectID != "o1" {
		t.Fatal(result, err)
	}
	result, err = b.Commit(ctx, "lib", []synccloud.Change{{EntityID: "e", BaseRevision: 1, ObjectID: "o2"}})
	if err != nil || result[0].Revision != 2 {
		t.Fatal(result, err)
	}
	old, err := a.Download(ctx, "lib", []string{"o1"})
	if err != nil || string(old[0].Data) != "one" {
		t.Fatal(err)
	}
	page, err := a.Changes(ctx, "lib", 0)
	if err != nil || len(page.Changes) != 1 || page.Next != 2 {
		t.Fatal(page, err)
	}
}

func TestConcurrentCommitCAS(t *testing.T) {
	ctx := context.Background()
	s := NewServer(100)
	c := s.Client()
	_, _ = c.CreateLibrary(ctx, synccloud.Library{LibraryID: "lib"})
	_ = c.Upload(ctx, "lib", []synccloud.Object{{ID: "a", Data: []byte("a")}, {ID: "b", Data: []byte("b")}})
	var wg sync.WaitGroup
	results := make(chan string, 2)
	for _, id := range []string{"a", "b"} {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			r, e := s.Client().Commit(ctx, "lib", []synccloud.Change{{EntityID: "entity", ObjectID: id}})
			if e != nil {
				results <- "error"
				return
			}
			results <- r[0].Status
		}(id)
	}
	wg.Wait()
	close(results)
	count := map[string]int{}
	for r := range results {
		count[r]++
	}
	if count["accepted"] != 1 || count["conflict"] != 1 {
		t.Fatal(count)
	}
}
