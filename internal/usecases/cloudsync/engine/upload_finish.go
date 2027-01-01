package engine

import "context"

func (e *Engine) finishBatch(ctx context.Context, libraryID string, jobs []uploadJob, changes []Change, results []Result) (bool, error) {
	byEntity := map[string]Result{}
	for _, result := range results {
		byEntity[result.EntityID] = result
	}
	conflict := false
	for i, job := range jobs {
		result, ok := byEntity[changes[i].EntityID]
		if !ok {
			return false, temporary()
		}
		accepted := result.Status == "accepted" || (result.Status == "conflict" && result.ObjectID != "" && result.ObjectID == changes[i].ObjectID)
		if accepted {
			base := string(job.content)
			if job.deleted {
				base = ""
			}
			revision := result.Revision
			if revision == 0 {
				revision = job.revision + 1
			}
			if err := e.store.ConfirmSync(ctx, libraryID, job.kind, job.id, job.stamp, revision, base); err != nil {
				return false, err
			}
			if err := e.store.ClearSyncInflight(ctx, job.kind, job.id); err != nil {
				return false, err
			}
			continue
		}
		if result.Status == "conflict" && result.Deleted && !job.deleted && job.revision == 0 {
			if err := e.store.SaveSyncBase(ctx, libraryID, job.kind, job.id, result.Revision, ""); err != nil {
				return false, err
			}
			if err := e.store.ClearSyncInflight(ctx, job.kind, job.id); err != nil {
				return false, err
			}
			continue
		}
		if err := e.store.ClearSyncInflight(ctx, job.kind, job.id); err != nil {
			return false, err
		}
		conflict = true
	}
	return conflict, nil
}
