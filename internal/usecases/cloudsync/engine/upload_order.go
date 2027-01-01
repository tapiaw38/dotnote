package engine

import "dotnote/internal/domain"

func orderUploads(jobs []uploadJob) []uploadJob {
	var books, templates, notes, delNotes, delTemplates, delBooks []uploadJob
	for _, job := range jobs {
		switch {
		case job.deleted && job.kind == domain.SyncKindNote:
			delNotes = append(delNotes, job)
		case job.deleted && job.kind == domain.SyncKindTemplate:
			delTemplates = append(delTemplates, job)
		case job.deleted:
			delBooks = append(delBooks, job)
		case job.kind == domain.SyncKindNotebook:
			books = append(books, job)
		case job.kind == domain.SyncKindTemplate:
			templates = append(templates, job)
		default:
			notes = append(notes, job)
		}
	}
	out := append([]uploadJob{}, sortBooks(books, false)...)
	out = append(out, templates...)
	out = append(out, notes...)
	out = append(out, delNotes...)
	out = append(out, delTemplates...)
	return append(out, sortBooks(delBooks, true)...)
}

func sortBooks(jobs []uploadJob, childrenFirst bool) []uploadJob {
	byID := map[string]uploadJob{}
	for _, job := range jobs {
		byID[job.id] = job
	}
	ordered := []uploadJob{}
	seen := map[string]bool{}
	var visit func(string)
	visit = func(id string) {
		if seen[id] {
			return
		}
		seen[id] = true
		job, ok := byID[id]
		if !ok {
			return
		}
		if !childrenFirst && job.parent != "" {
			visit(job.parent)
		}
		if childrenFirst {
			for _, other := range jobs {
				if other.parent == id {
					visit(other.id)
				}
			}
		}
		ordered = append(ordered, job)
	}
	for _, job := range jobs {
		visit(job.id)
	}
	return ordered
}

func batchEnd(jobs []uploadJob, start int) int {
	size := 0
	end := start
	for end < len(jobs) && end-start < 100 {
		next := size + len(jobs[end].content)
		if end > start && next > 32<<20 {
			break
		}
		size = next
		end++
	}
	if end == start {
		return start + 1
	}
	return end
}
