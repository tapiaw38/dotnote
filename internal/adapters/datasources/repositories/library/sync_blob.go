package library

type SyncBlob struct {
	EntityID          string
	Revision          int64
	ObjectID          string
	Deleted           bool
	UnreferencedSince int64
}
