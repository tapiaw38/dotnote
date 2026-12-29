package library

import (
	"context"
	"database/sql"
	"dotnote/internal/domain"
	"encoding/json"
)

func readExtrasTx(ctx context.Context, tx *sql.Tx, query string) (map[string]json.RawMessage, error) {
	extras := map[string]json.RawMessage{}
	err := eachRow(ctx, tx, func(rows *sql.Rows) error {
		var id, extra string
		if err := rows.Scan(&id, &extra); err != nil {
			return err
		}
		extras[id] = json.RawMessage(extra)
		return nil
	}, query)
	return extras, err
}

func saveNotebooksTx(ctx context.Context, tx *sql.Tx, books []domain.Notebook) error {
	oldExtras, err := readExtrasTx(ctx, tx, `SELECT id, extra_json FROM notebooks`)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM notebooks`); err != nil {
		return err
	}
	for i, book := range books {
		extra := oldExtras[book.ID]
		if len(extra) == 0 {
			extra = json.RawMessage(`{}`)
		}
		rawDoc := mergeNotebookRaw(book, extra)
		if _, err := tx.ExecContext(ctx, `INSERT INTO notebooks(id,seq,name,name_fold,parent_id,icon,ord,extra_json,notebook_json) VALUES(?,?,?,?,?,?,?,?,?)`, book.ID, i, book.Name, fold(book.Name), book.ParentID, book.Icon, book.Order, string(extra), string(rawDoc)); err != nil {
			return err
		}
	}
	return nil
}

func saveTemplatesTx(ctx context.Context, tx *sql.Tx, templates []domain.Template) error {
	oldExtras, err := readExtrasTx(ctx, tx, `SELECT id, extra_json FROM templates`)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM templates`); err != nil {
		return err
	}
	for i, tmpl := range templates {
		extra := oldExtras[tmpl.ID]
		if len(extra) == 0 {
			extra = json.RawMessage(`{}`)
		}
		if err := insertTemplateTx(ctx, tx, tmpl, i, extra, mergeTemplateRaw(tmpl, extra)); err != nil {
			return err
		}
	}
	return nil
}
