package library

type SyncInflight struct {
	Kind        string
	ID          string
	ObjectID    string
	Revision    int64
	ContentJSON string
}
