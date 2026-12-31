package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"dotnote/internal/platform/notelink"
	"dotnote/internal/usecases/library"
)

func (r runner) show(ctx context.Context, args arguments) error {
	if len(args.values) != 1 {
		return commandError{message: "Usage: dotnote show <note>", code: 2}
	}
	id, err := r.resolve(ctx, args.values[0])
	if err != nil {
		return err
	}
	var note library.GetNoteOutput
	response, err := r.backend.Read(ctx, id)
	if err = decodeResponse(response, err, &note); err != nil {
		return err
	}
	width, height := 80, 24
	if r.terminal {
		width, height = terminalSize(r.stdout.Fd())
	}
	book := "Unfiled"
	if note.Data.NotebookID != nil {
		var notebooks library.ListNotebooksOutput
		response, err = r.backend.Notebooks(ctx)
		if err = decodeResponse(response, err, &notebooks); err != nil {
			return err
		}
		for _, notebook := range notebooks.Data {
			if notebook.ID == *note.Data.NotebookID {
				book = notebook.Name
				break
			}
		}
	}
	metadata := fmt.Sprintf("%s · %s · %s", singleLine(book), singleLine(note.Data.Status), age(note.Data.UpdatedAt))
	var link string
	if target, ok := notelink.Parse("dotnote:" + id); ok {
		link = target.String()
	}
	rendered := renderShow(note.Data.Title, metadata, note.Data.Body, width, terminalStyle(r.terminal), link)
	if r.terminal && screenLines(rendered, width) > height {
		return r.page(ctx, rendered)
	}
	_, err = fmt.Fprint(r.out, rendered)
	return err
}

func screenLines(value string, width int) int {
	if width < 1 {
		width = 80
	}
	count := 0
	for _, line := range strings.Split(strings.TrimSuffix(value, "\n"), "\n") {
		columns := displayWidth(line)
		if columns == 0 {
			count++
		} else {
			count += (columns + width - 1) / width
		}
	}
	return count
}

func (r runner) page(ctx context.Context, rendered string) error {
	pager := os.Getenv("PAGER")
	if pager == "" {
		pager = "less"
		if _, err := exec.LookPath(pager); err != nil {
			pager = "more"
		}
	}
	args, err := splitEditor(pager)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Stdin = strings.NewReader(rendered)
	cmd.Stdout, cmd.Stderr = r.stdout, r.stderr
	if _, exists := os.LookupEnv("LESS"); !exists && filepath.Base(args[0]) == "less" {
		cmd.Env = append(os.Environ(), "LESS=FRX")
	}
	return runChild(cmd)
}
