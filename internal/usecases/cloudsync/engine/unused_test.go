package engine_test

import (
	"context"
	"errors"
	"testing"

	"dotnote/internal/adapters/integrations/synccloud"
	"dotnote/internal/adapters/integrations/synccloud/memory"
)

func compressPref(t *testing.T, item *profile) bool {
	t.Helper()
	reader, ok := item.repo.(interface {
		SyncCompressImages(context.Context) (bool, error)
	})
	if !ok {
		t.Fatal("missing preference store")
	}
	enabled, err := reader.SyncCompressImages(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return enabled
}

func TestUnusedReportRunsOnceAndFailureDoesNotStopSync(t *testing.T) {
	server := memory.NewServer(0)
	client := itemsClient(server)
	item := openProfile(t, client)
	activate(t, []*profile{item}, server)
	id := putBlob(t, item, pngBlob)
	addNote(t, item.repo, "pic", "Pic", cite(id), nil)
	item.sync(t)
	editNote(t, item.repo, "pic", "gone")
	item.sync(t)
	list, err := server.Client().ListUnused(context.Background())
	if err != nil || list.Count != 1 {
		t.Fatalf("reported %+v %v", list, err)
	}
	reports := 0
	server.SetHook(func(_ context.Context, operation, phase string) error {
		if operation == "ReportUnused" && phase == "before" {
			reports++
		}
		return nil
	})
	editNote(t, item.repo, "pic", "still gone")
	item.sync(t)
	if reports != 0 {
		t.Fatalf("resent %d", reports)
	}
	server.SetHook(func(_ context.Context, operation, phase string) error {
		if operation == "ReportUnused" && phase == "before" {
			return errors.New("report failed")
		}
		return nil
	})
	editNote(t, item.repo, "pic", cite(id))
	item.sync(t)
	editNote(t, item.repo, "pic", "gone again")
	if err := item.engine.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	status, err := item.engine.Status(context.Background())
	if err != nil || status.Phase == "paused" {
		t.Fatalf("status %+v %v", status, err)
	}
	reports = 0
	server.SetHook(func(_ context.Context, operation, phase string) error {
		if operation == "ReportUnused" && phase == "before" {
			reports++
		}
		return nil
	})
	item.sync(t)
	if reports != 1 {
		t.Fatalf("retry %d", reports)
	}
}

func TestUnusedReportSendsAnEmptyListAfterRestart(t *testing.T) {
	server := memory.NewServer(0)
	client := itemsClient(server)
	item := openProfile(t, client)
	activate(t, []*profile{item}, server)
	id := putBlob(t, item, pngBlob)
	addNote(t, item.repo, "pic", "Pic", cite(id), nil)
	item.sync(t)
	editNote(t, item.repo, "pic", "gone")
	item.sync(t)
	list, err := server.Client().ListUnused(context.Background())
	if err != nil || list.Count != 1 {
		t.Fatalf("reported %+v %v", list, err)
	}
	editNote(t, item.repo, "pic", cite(id))
	item.restart()
	item.sync(t)
	list, err = server.Client().ListUnused(context.Background())
	if err != nil || list.Count != 0 {
		t.Fatalf("cleared %+v %v", list, err)
	}
}

func TestCompressionPreferenceFollowsLibraryAndUnusedDeleteReturns(t *testing.T) {
	server := memory.NewServer(0)
	client := itemsClient(server)
	items := []*profile{openProfile(t, client), openProfile(t, client)}
	activate(t, items, server)
	if compressPref(t, items[1]) != true {
		t.Fatal("default compression")
	}
	if _, err := server.Client().PutPreferences(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	items[1].sync(t)
	if compressPref(t, items[1]) {
		t.Fatal("preference stayed on")
	}
	id := putBlob(t, items[0], pngBlob)
	addNote(t, items[0].repo, "shot", "Last title", cite(id), nil)
	syncAll(t, items...)
	editNote(t, items[0].repo, "shot", "removed")
	syncAll(t, items...)
	list, err := server.Client().ListUnused(context.Background())
	if err != nil || list.Count != 1 {
		t.Fatalf("unused %+v %v", list, err)
	}
	deleted, err := server.Client().DeleteUnused(context.Background(), []synccloud.UnusedRef{{EntityID: list.Items[0].EntityID, Revision: list.Items[0].Revision}})
	if err != nil || deleted.Deleted != 1 {
		t.Fatalf("delete %+v %v", deleted, err)
	}
	syncAll(t, items...)
	rows, err := items[1].repo.ListSyncBlobs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	gone := false
	for _, row := range rows {
		if row.EntityID == list.Items[0].EntityID && row.Deleted {
			gone = true
		}
	}
	if !gone {
		t.Fatal("delete did not arrive")
	}
	editNote(t, items[0].repo, "shot", cite(id))
	syncAll(t, items...)
	if !blobPresent(t, items[1], id) {
		t.Fatal("re-cited blob missing")
	}
}
