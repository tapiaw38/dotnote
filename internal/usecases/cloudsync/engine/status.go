package engine

type Status struct {
	Phase          string
	Reason         string
	LastSyncedAt   *int64
	Pending        int
	Conflicts      int
	Skipped        int
	CompressImages bool
}
