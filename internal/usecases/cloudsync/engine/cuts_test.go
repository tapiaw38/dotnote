package engine_test

import (
	"context"
	"errors"
	"testing"

	"dotnote/internal/adapters/integrations/synccloud/memory"
)

func TestCutAtEachStepConverges(t *testing.T) {
	steps := []string{"GetLibrary", "Changes", "Download", "Upload", "Commit"}
	phases := []string{"before", "after"}
	for _, step := range steps {
		for _, phase := range phases {
			server := memory.NewServer(0)
			client := itemsClient(server)
			items := []*profile{openProfile(t, client), openProfile(t, client)}
			activate(t, items, server)
			addNote(t, items[0].repo, "cut", "Cut", "body", nil)
			var fired bool
			server.SetHook(func(_ context.Context, operation, when string) error {
				if operation == step && when == phase && !fired {
					fired = true
					return errors.New("cut")
				}
				return nil
			})
			_ = items[0].engine.Sync(context.Background())
			server.SetHook(nil)
			items[0].restart()
			syncAll(t, items...)
			sameLibraries(t, items...)
			if libraryOf(t, items[1].repo).NoteByID("cut") == nil {
				t.Fatalf("%s %s lost note", step, phase)
			}
		}
	}
}
