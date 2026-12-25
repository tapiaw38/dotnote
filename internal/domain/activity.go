package domain

import (
	"slices"
	"time"
)

const activityDays = 400

func activityDate(at time.Time) string {
	return at.In(time.Local).Format(time.DateOnly)
}

func activityCutoff(now time.Time) string {
	return activityDate(now.AddDate(0, 0, -activityDays))
}

func dateOfMillis(millis float64) string {
	return activityDate(time.UnixMilli(int64(millis)))
}

func (l *Library) EnsureActivity(now time.Time) {
	if l.Activity != nil {
		return
	}
	l.Activity = map[string]DayActivity{}
	counted := map[string]bool{}
	cutoff := activityCutoff(now)
	for _, note := range l.Notes {
		l.countCreation(note, cutoff)
		l.countRevisions(note, cutoff, counted)
	}
	l.TrimActivity(now)
}

func (l *Library) countCreation(note Note, cutoff string) {
	if note.CreatedAt == nil || *note.CreatedAt == 0 {
		return
	}
	if date := dateOfMillis(*note.CreatedAt); date >= cutoff {
		l.addActivity(date, DayActivity{Created: 1})
	}
}

func (l *Library) countRevisions(note Note, cutoff string, counted map[string]bool) {
	for _, revision := range note.Revisions {
		at := revision.SavedAt
		if at == 0 {
			at = revision.UpdatedAt
		}
		date := dateOfMillis(at)
		key := date + "|" + note.ID
		if date >= cutoff && !counted[key] {
			counted[key] = true
			l.addActivity(date, DayActivity{Edited: 1})
		}
	}
}

func (l *Library) addActivity(date string, delta DayActivity) {
	day := l.Activity[date]
	day.Created += delta.Created
	day.Edited += delta.Edited
	l.Activity[date] = day
}

func (l *Library) TrimActivity(now time.Time) {
	if len(l.Activity) == 0 {
		return
	}
	cutoff := activityCutoff(now)
	dates := make([]string, 0, len(l.Activity))
	for date := range l.Activity {
		if date < cutoff {
			delete(l.Activity, date)
			continue
		}
		dates = append(dates, date)
	}
	if len(dates) <= activityDays {
		return
	}
	slices.Sort(dates)
	for _, date := range dates[:len(dates)-activityDays] {
		delete(l.Activity, date)
	}
}

func (l *Library) StaleActivityDay(now time.Time) bool {
	return l.ActivityDay != "" && l.ActivityDay != activityDate(now)
}

func (l *Library) RollActivityDay(now time.Time) {
	if l.ActivityDay != activityDate(now) {
		l.ActivityDay = ""
		l.ActivityIDs = nil
	}
}

func (l *Library) RecordCreation(now time.Time) {
	l.RollActivityDay(now)
	l.EnsureActivity(now)
	l.addActivity(activityDate(now), DayActivity{Created: 1})
	l.TrimActivity(now)
}

func (l *Library) RecordEdit(noteID string, now time.Time) {
	l.RollActivityDay(now)
	l.EnsureActivity(now)
	if slices.Contains(l.ActivityIDs, noteID) {
		return
	}
	date := activityDate(now)
	l.ActivityDay = date
	l.ActivityIDs = append(l.ActivityIDs, noteID)
	l.addActivity(date, DayActivity{Edited: 1})
	l.TrimActivity(now)
}

func (l *Library) RecordChanges(before *Library, now time.Time) {
	l.EnsureActivity(now)
	previous := make(map[string]Note, len(before.Notes))
	for _, note := range before.Notes {
		previous[note.ID] = note
	}
	for _, note := range l.Notes {
		old, existed := previous[note.ID]
		switch {
		case !existed:
			l.RecordCreation(now)
		case !old.SameTrackedFields(note):
			l.RecordEdit(note.ID, now)
		}
	}
}

func (l *Library) Apply(now time.Time, change func(*Library) (bool, error)) (bool, error) {
	before := l.Clone()
	l.EnsureActivity(now)
	changed, err := change(l)
	if err != nil || !changed {
		return false, err
	}
	l.RecordChanges(before, now)
	return true, nil
}
