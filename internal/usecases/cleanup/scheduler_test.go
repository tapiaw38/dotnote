package cleanup_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
	"dotnote/internal/usecases/cleanup"
	"github.com/stretchr/testify/require"
)

type scheduleLibrary struct{ purges atomic.Int64 }

func (l *scheduleLibrary) PurgeTrash(context.Context, time.Time) error { l.purges.Add(1); return nil }
func (l *scheduleLibrary) CleanAttachments(_ context.Context, fn func(*domain.Library, map[string]string, map[string]int64) (library.AttachmentCleanupChanges, error)) error {
	_, err := fn(&domain.Library{}, map[string]string{}, map[string]int64{})
	return err
}

type scheduleFiles struct{ scans atomic.Int64 }

func (f *scheduleFiles) WithCleanup(fn func(attachments.CleanupFiles) error) error {
	f.scans.Add(1)
	return fn(f)
}
func (f *scheduleFiles) ReferencedIDs(string) []string            { return nil }
func (f *scheduleFiles) List() ([]attachments.CleanupFile, error) { return nil, nil }
func (f *scheduleFiles) Remove(string) error                      { return nil }

func TestSchedulerStartupResumeAndClose(t *testing.T) {
	var clock atomic.Int64
	clock.Store(time.Now().UnixMilli())
	lib, files := &scheduleLibrary{}, &scheduleFiles{}
	service := cleanup.New(lib, files, backupLock{}, nil, func() time.Time { return time.UnixMilli(clock.Load()) })
	scheduler := cleanup.NewScheduler(service, time.Hour)
	scheduler.Start()
	require.Eventually(t, func() bool { return lib.purges.Load() == 1 && files.scans.Load() == 1 }, time.Second, time.Millisecond)
	for range 5 {
		scheduler.Changed()
	}
	time.Sleep(20 * time.Millisecond)
	require.EqualValues(t, 1, files.scans.Load())
	clock.Add(int64((25 * time.Hour) / time.Millisecond))
	scheduler.Resume()
	require.Eventually(t, func() bool { return lib.purges.Load() == 2 && files.scans.Load() == 2 }, time.Second, time.Millisecond)
	scheduler.Close()
	scheduler.Resume()
	require.EqualValues(t, 2, lib.purges.Load())
}

func TestSchedulerScansOnceAfterManyChanges(t *testing.T) {
	lib, files := &scheduleLibrary{}, &scheduleFiles{}
	scheduler := cleanup.NewScheduler(cleanup.New(lib, files, backupLock{}, nil, time.Now), 50*time.Millisecond)
	scheduler.Start()
	defer scheduler.Close()
	require.Eventually(t, func() bool { return files.scans.Load() == 1 }, time.Second, time.Millisecond)
	for range 10 {
		scheduler.Changed()
	}
	require.Eventually(t, func() bool { return files.scans.Load() == 2 }, time.Second, time.Millisecond)
	time.Sleep(150 * time.Millisecond)
	require.EqualValues(t, 2, files.scans.Load())
	require.EqualValues(t, 1, lib.purges.Load())
}

type brokenPending struct{}

func (brokenPending) WithPendingBodies(func([]string) error) error {
	return errors.New("unavailable")
}

func TestTrashIsPurgedWhenProposalsCannotBeRead(t *testing.T) {
	lib, files := &scheduleLibrary{}, &scheduleFiles{}
	scheduler := cleanup.NewScheduler(cleanup.New(lib, files, backupLock{}, brokenPending{}, time.Now), time.Hour)
	scheduler.Start()
	defer scheduler.Close()
	require.Eventually(t, func() bool { return lib.purges.Load() == 1 }, time.Second, time.Millisecond)
	require.Zero(t, files.scans.Load())
}
