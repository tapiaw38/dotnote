package engine

type journal struct {
	Files
	dry      bool
	root     string
	created  []string
	previous map[string]string
}

func (j *journal) WriteNote(root, rel, body string) error {
	current, existed, err := j.ReadNote(root, rel)
	if err != nil {
		return err
	}
	j.root = root
	switch {
	case !existed:
		j.created = append(j.created, rel)
	case current != body:
		if j.previous == nil {
			j.previous = map[string]string{}
		}
		if _, kept := j.previous[rel]; !kept {
			j.previous[rel] = current
		}
	}
	if j.dry {
		return nil
	}
	return j.Files.WriteNote(root, rel, body)
}

func (j *journal) undo() {
	for _, rel := range j.created {
		_ = j.Files.RemoveNote(j.root, rel)
	}
	for rel, body := range j.previous {
		_ = j.Files.WriteNote(j.root, rel, body)
	}
}
