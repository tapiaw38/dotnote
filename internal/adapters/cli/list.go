package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"text/tabwriter"
	"time"

	"dotnote/internal/usecases/library"
)

func (r runner) list(ctx context.Context, args arguments) error {
	fields, err := noteFields(args.fields)
	if err != nil {
		return err
	}
	query, err := listQuery(args)
	if err != nil {
		return err
	}
	var result library.SearchNotesOutput
	response, err := r.backend.Search(ctx, query)
	if err = decodeResponse(response, err, &result); err != nil {
		return err
	}
	sort.SliceStable(result.Data, func(i, j int) bool { return result.Data[i].UpdatedAt > result.Data[j].UpdatedAt })
	if args.limit > 0 && len(result.Data) > args.limit {
		result.Data = result.Data[:args.limit]
	}
	if len(fields) > 0 {
		return r.listFields(result.Data, fields, args.json)
	}
	if args.json {
		return r.json(map[string]any{"notes": result.Data})
	}
	if len(result.Data) == 0 {
		return nil
	}
	var notebooks library.ListNotebooksOutput
	response, err = r.backend.Notebooks(ctx)
	if err = decodeResponse(response, err, &notebooks); err != nil {
		return err
	}
	names := map[string]string{}
	for _, notebook := range notebooks.Data {
		names[notebook.ID] = notebook.Name
	}
	writer := tabwriter.NewWriter(r.out, 0, 4, 2, ' ', 0)
	for _, note := range result.Data {
		id := note.ID
		if len(id) > 8 {
			id = id[:8]
		}
		book := "Unfiled"
		if note.NotebookID != nil {
			book = names[*note.NotebookID]
		}
		title := note.Title
		status := note.Status
		id, book, title, status = singleLine(id), singleLine(book), singleLine(title), singleLine(status)
		if _, err := fmt.Fprintf(writer, "%s\t%s\t%s\t%s\t%s\n", id, status, book, title, age(note.UpdatedAt)); err != nil {
			return err
		}
	}
	return writer.Flush()
}

func age(millis float64) string {
	elapsed := time.Since(time.UnixMilli(int64(millis)))
	switch {
	case elapsed < time.Minute:
		return "now"
	case elapsed < time.Hour:
		return fmt.Sprintf("%dm", int(elapsed.Minutes()))
	case elapsed < 24*time.Hour:
		return fmt.Sprintf("%dh", int(elapsed.Hours()))
	default:
		return fmt.Sprintf("%dd", int(elapsed.Hours()/24))
	}
}

func (r runner) json(value any) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if r.terminal {
		encoded = []byte(escapeJSONControls(string(encoded)))
	}
	_, err = fmt.Fprintln(r.out, string(encoded))
	return err
}

var _ io.Writer = (*tabwriter.Writer)(nil)
