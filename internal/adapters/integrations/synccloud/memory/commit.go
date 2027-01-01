package memory

import (
	"context"
	"sort"
	"time"

	"dotnote/internal/adapters/integrations/synccloud"
)

func (c *Client) Commit(ctx context.Context, id string, changes []synccloud.Change) ([]synccloud.Result, error) {
	s := c.server
	if err := s.invoke(ctx, "Commit", "before"); err != nil {
		return nil, err
	}
	s.mu.Lock()
	if err := s.requireLibrary(id); err != nil {
		s.mu.Unlock()
		return nil, err
	}
	seenEntities := map[string]bool{}
	seenObjects := map[string]bool{}
	for _, change := range changes {
		if change.EntityID == "" || change.BaseRevision < 0 || seenEntities[change.EntityID] || (change.Deleted && change.ObjectID != "") || (!change.Deleted && change.ObjectID == "") {
			s.mu.Unlock()
			return nil, synccloud.ErrObjectInvalid
		}
		seenEntities[change.EntityID] = true
		if !change.Deleted {
			if seenObjects[change.ObjectID] {
				s.mu.Unlock()
				return nil, synccloud.ErrObjectInvalid
			}
			seenObjects[change.ObjectID] = true
			obj := s.objects[change.ObjectID]
			if obj == nil || (obj.state != "pending" && s.entities[change.EntityID].Revision == change.BaseRevision) {
				s.mu.Unlock()
				return nil, synccloud.ErrObjectInvalid
			}
		}
	}
	results := make([]synccloud.Result, 0, len(changes))
	for _, change := range changes {
		old := s.entities[change.EntityID]
		if old.Revision != change.BaseRevision {
			results = append(results, synccloud.Result{EntityID: change.EntityID, Status: "conflict", Revision: old.Revision, Seq: old.Seq, ObjectID: old.ObjectID, Deleted: old.Deleted})
			continue
		}
		if old.ObjectID != "" {
			if obj := s.objects[old.ObjectID]; obj != nil {
				obj.state = "superseded"
			}
		}
		if !change.Deleted {
			s.objects[change.ObjectID].state = "live"
		}
		s.library.LastSeq++
		next := synccloud.RemoteChange{EntityID: change.EntityID, Revision: old.Revision + 1, Seq: s.library.LastSeq, ObjectID: change.ObjectID, Deleted: change.Deleted, UpdatedAt: time.Now().UTC()}
		s.entities[change.EntityID] = next
		results = append(results, synccloud.Result{EntityID: change.EntityID, Status: "accepted", Revision: next.Revision, Seq: next.Seq, ObjectID: next.ObjectID, Deleted: next.Deleted})
	}
	s.mu.Unlock()
	if err := s.invoke(ctx, "Commit", "after"); err != nil {
		return nil, err
	}
	return results, nil
}

func (c *Client) Changes(ctx context.Context, id string, after int64) (synccloud.ChangesPage, error) {
	s := c.server
	if err := s.invoke(ctx, "Changes", "before"); err != nil {
		return synccloud.ChangesPage{}, err
	}
	s.mu.Lock()
	if err := s.requireLibrary(id); err != nil {
		s.mu.Unlock()
		return synccloud.ChangesPage{}, err
	}
	if after < 0 {
		s.mu.Unlock()
		return synccloud.ChangesPage{}, synccloud.ErrObjectInvalid
	}
	out := synccloud.ChangesPage{Next: after}
	for _, item := range s.entities {
		if item.Seq > after {
			out.Changes = append(out.Changes, item)
		}
	}
	s.mu.Unlock()
	sort.Slice(out.Changes, func(i, j int) bool { return out.Changes[i].Seq < out.Changes[j].Seq })
	if len(out.Changes) > 500 {
		out.HasMore = true
		out.Changes = out.Changes[:500]
	}
	if len(out.Changes) > 0 {
		out.Next = out.Changes[len(out.Changes)-1].Seq
	}
	if err := s.invoke(ctx, "Changes", "after"); err != nil {
		return synccloud.ChangesPage{}, err
	}
	return out, nil
}
