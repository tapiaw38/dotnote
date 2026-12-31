package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"

	"dotnote/internal/usecases/library"
)

const editorPollInterval = 200 * time.Millisecond

func (r runner) syncEditor(ctx context.Context, process *exec.Cmd, path string, note library.NoteOutputData) error {
	savedInfo, err := os.Stat(path)
	if err != nil {
		return retained(path, err)
	}
	finished := make(chan error, 1)
	go func() { finished <- runChild(process) }()
	ticker := time.NewTicker(editorPollInterval)
	defer ticker.Stop()
	base := note.Body
	var pending os.FileInfo
	for {
		select {
		case err := <-finished:
			if err != nil {
				return retained(path, err)
			}
			return r.finishEditorSync(ctx, path, note, base)
		case <-ticker.C:
			info, err := os.Stat(path)
			if err != nil || !info.Mode().IsRegular() || sameEditSnapshot(info, savedInfo) {
				pending = nil
				continue
			}
			if !sameEditSnapshot(info, pending) {
				pending = info
				continue
			}
			edited, err := readEdit(path)
			after, statErr := os.Stat(path)
			if err != nil || statErr != nil || !sameEditSnapshot(info, after) {
				continue
			}
			if !unchangedEdit(base, edited) {
				if err := r.saveEditorBody(ctx, note, base, edited); err != nil {
					<-finished
					return retainedSyncError(path, err)
				}
				base = edited
			}
			savedInfo, pending = after, nil
		}
	}
}

func sameEditSnapshot(left, right os.FileInfo) bool {
	return right != nil && os.SameFile(left, right) && left.Size() == right.Size() && left.ModTime().Equal(right.ModTime())
}

func retainedSyncError(path string, err error) error {
	var conflict commandError
	if errors.As(err, &conflict) && conflict.code == 4 {
		return commandError{message: fmt.Sprintf("%s Edited text is retained at %s", err, path), code: 4}
	}
	return retained(path, err)
}

func (r runner) finishEditorSync(ctx context.Context, path string, note library.NoteOutputData, base string) error {
	edited, err := readEdit(path)
	if err != nil {
		return retained(path, err)
	}
	if unchangedEdit(base, edited) {
		edited = base
	} else {
		err = r.saveEditorBody(ctx, note, base, edited)
		var conflict commandError
		if err != nil && !(errors.As(err, &conflict) && conflict.code == 4) {
			return retained(path, err)
		}
	}
	if removeErr := os.Remove(path); removeErr != nil {
		return removeErr
	}
	if err != nil {
		return err
	}
	if edited == note.Body {
		_, err = fmt.Fprintln(r.out, "No changes.")
	} else {
		added, removed := changedLines(note.Body, edited)
		_, err = fmt.Fprintf(r.out, "Saved: %d lines added, %d removed.\n", added, removed)
	}
	return err
}
