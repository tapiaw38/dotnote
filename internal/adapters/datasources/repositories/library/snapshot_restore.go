package library

import (
	"context"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"errors"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

func (r *repository) RestoreSnapshotBytes(ctx context.Context, data []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	if err := ValidateSnapshotBytes(ctx, data); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	profileDir := r.profileDir
	if profileDir == "" && r.path != "" {
		profileDir = filepath.Dir(r.path)
	}
	if profileDir == "" {
		return apperrors.NewApplicationError(mappings.LibraryProfileUnavailableError, nil)
	}
	if err := os.MkdirAll(profileDir, 0o700); err != nil {
		return err
	}
	target := filepath.Join(profileDir, "library.sqlite")
	temp, err := os.CreateTemp(profileDir, ".library-restore-*.sqlite")
	if err != nil {
		return err
	}
	tempName := temp.Name()
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		_ = os.Remove(tempName)
		return err
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		_ = os.Remove(tempName)
		return err
	}
	if err := temp.Close(); err != nil {
		_ = os.Remove(tempName)
		return err
	}
	defer removeSQLiteFiles(tempName)
	if err := prepareRestoreFile(ctx, tempName); err != nil {
		return err
	}
	if err := clearRestoredSync(ctx, tempName); err != nil {
		return err
	}
	wasOpen := r.db != nil
	if wasOpen {
		var busy, logFrames, checkpointed int
		if err := r.db.QueryRowContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`).Scan(&busy, &logFrames, &checkpointed); err != nil {
			return err
		}
		if busy != 0 {
			return errors.New("cannot restore while the library is in use")
		}
		if err := r.db.Close(); err != nil {
			return err
		}
		r.db = nil
	}
	if err := os.Rename(tempName, target); err != nil {
		if wasOpen {
			r.db, r.err = connect(context.WithoutCancel(ctx), target)
		}
		return err
	}

	_ = os.Remove(target + "-wal")
	_ = os.Remove(target + "-shm")
	r.path = target
	db, err := connect(ctx, target)
	if err != nil {
		r.err = err
		return err
	}
	r.db = db
	r.err = nil
	if err := r.checkStoredNotesLocked(ctx); err != nil {
		db.Close()
		r.db = nil
		r.err = err
		return err
	}
	if err := r.verifyDerived(ctx); err != nil {
		r.derivedNote = "Search index was rebuilt from canonical records after restore."
	}
	return nil
}
