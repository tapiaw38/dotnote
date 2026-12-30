package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"dotnote/internal/domain"
	"dotnote/internal/usecases/library"
)

func (r runner) edit(ctx context.Context, args arguments) error {
	if len(args.values) != 1 {
		return commandError{message: "Usage: dotnote edit <note>", code: 2}
	}
	id, err := r.resolve(ctx, args.values[0])
	if err != nil {
		return err
	}
	var current library.GetNoteOutput
	response, err := r.backend.Read(ctx, id)
	if err = decodeResponse(response, err, &current); err != nil {
		return err
	}
	editor := os.Getenv("VISUAL")
	if editor == "" {
		editor = os.Getenv("EDITOR")
	}
	command, err := splitEditor(editor)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp("", "dotnote-edit-*.md")
	if err != nil {
		return err
	}
	path := file.Name()
	if err = file.Chmod(0o600); err == nil {
		_, err = file.WriteString(current.Data.Body)
	}
	closeErr := file.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return retained(path, err)
	}
	process := exec.CommandContext(ctx, command[0], append(command[1:], path)...)
	process.Stdin, process.Stdout, process.Stderr = r.stdin, r.stdout, r.stderr
	if err = runChild(process); err != nil {
		return retained(path, err)
	}
	edited, err := readEdit(path)
	if err != nil {
		return retained(path, err)
	}
	if edited == current.Data.Body || (!strings.HasSuffix(current.Data.Body, "\n") && edited == current.Data.Body+"\n") {
		if err = os.Remove(path); err != nil {
			return err
		}
		_, err = fmt.Fprintln(r.out, "No changes.")
		return err
	}
	var saved library.SaveNoteEditOutput
	response, err = r.backend.Save(ctx, id, current.Data.Title, current.Data.Body, current.Data.Title, edited)
	if err = decodeResponse(response, err, &saved); err != nil {
		return retained(path, err)
	}
	if err = os.Remove(path); err != nil {
		return err
	}
	if saved.Data.Copy != nil {
		copy := saved.Data.Copy
		id := copy.ID
		if len(id) > 8 {
			id = id[:8]
		}
		return commandError{message: fmt.Sprintf("The edit was saved as a conflict copy: %s (%s).", singleLine(copy.Title), singleLine(id)), code: 4}
	}
	added, removed := changedLines(current.Data.Body, edited)
	_, err = fmt.Fprintf(r.out, "Saved: %d lines added, %d removed.\n", added, removed)
	return err
}

func readEdit(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, domain.MaxNoteBytes+1))
	if err != nil {
		return "", err
	}
	if len(data) > domain.MaxNoteBytes {
		return "", fmt.Errorf("Note exceeds the 4 MiB size limit.")
	}
	return string(data), nil
}

func retained(path string, err error) error {
	return commandError{message: fmt.Sprintf("%s Edited text is retained at %s", err, path), code: 1}
}
