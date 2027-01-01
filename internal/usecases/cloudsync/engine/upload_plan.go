package engine

import (
	"dotnote/internal/domain"
	"dotnote/internal/platform/synccodec"
)

type uploadJob struct {
	kind     string
	id       string
	stamp    int64
	revision int64
	deleted  bool
	content  []byte
	parent   string
	objectID string
}

func pendingEqualsBase(item domain.SyncPending) (bool, error) {
	switch item.Kind {
	case domain.SyncKindNote:
		prior, err := decodeNoteBase(domain.SyncBase{ID: item.ID, BaseJSON: item.BaseJSON})
		if err != nil {
			return false, err
		}
		if item.Note == nil {
			return prior == nil, nil
		}
		return prior != nil && domain.SyncNoteEqual(*prior, *item.Note), nil
	case domain.SyncKindNotebook:
		prior, err := decodeBookBase(domain.SyncBase{ID: item.ID, BaseJSON: item.BaseJSON})
		if err != nil {
			return false, err
		}
		if item.Notebook == nil {
			return prior == nil, nil
		}
		return prior != nil && domain.SyncNotebookEqual(*prior, *item.Notebook), nil
	default:
		prior, err := decodeTemplateBase(domain.SyncBase{ID: item.ID, BaseJSON: item.BaseJSON})
		if err != nil {
			return false, err
		}
		if item.Template == nil {
			return prior == nil, nil
		}
		return prior != nil && domain.SyncTemplateEqual(*prior, *item.Template), nil
	}
}

func encodeJob(item domain.SyncPending) (uploadJob, error) {
	job := uploadJob{kind: item.Kind, id: item.ID, stamp: item.Stamp, revision: item.Revision}
	switch item.Kind {
	case domain.SyncKindNote:
		if item.Note == nil {
			job.deleted = item.Revision > 0 || item.BaseJSON != ""
			if !job.deleted {
				return job, errSkipLocal
			}
			return job, nil
		}
		raw, err := synccodec.EncodeNote(*item.Note)
		job.content = raw
		return job, err
	case domain.SyncKindNotebook:
		if item.Notebook == nil {
			job.deleted = item.Revision > 0 || item.BaseJSON != ""
			if !job.deleted {
				return job, errSkipLocal
			}
			if prior, err := decodeBookBase(domain.SyncBase{ID: item.ID, BaseJSON: item.BaseJSON}); err == nil && prior != nil && prior.ParentID != nil {
				job.parent = *prior.ParentID
			}
			return job, nil
		}
		if item.Notebook.ParentID != nil {
			job.parent = *item.Notebook.ParentID
		}
		raw, err := synccodec.EncodeNotebook(*item.Notebook)
		job.content = raw
		return job, err
	default:
		if item.Template == nil {
			job.deleted = item.Revision > 0 || item.BaseJSON != ""
			if !job.deleted {
				return job, errSkipLocal
			}
			return job, nil
		}
		raw, err := synccodec.EncodeTemplate(*item.Template)
		job.content = raw
		return job, err
	}
}

var errSkipLocal = errString("local only")

type errString string

func (e errString) Error() string { return string(e) }
