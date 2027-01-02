package cloudsync

type StatusOutputData struct {
	CompressImages bool   `json:"compressImages"`
	Phase          string `json:"phase"`
	Reason         string `json:"reason"`
	LastSyncedAt   *int64 `json:"lastSyncedAt"`
	Pending        int    `json:"pending"`
	Conflicts      int    `json:"conflicts"`
	Skipped        int    `json:"skipped"`
}

type UnusedImage struct {
	EntityID     string `json:"entityId"`
	Revision     int64  `json:"revision"`
	SizeBytes    int64  `json:"sizeBytes"`
	Since        int64  `json:"since"`
	AttachmentID string `json:"attachmentId"`
	NoteTitle    string `json:"noteTitle"`
}

type UnusedImagesData struct {
	Count int           `json:"count"`
	Bytes int64         `json:"bytes"`
	Items []UnusedImage `json:"items"`
}

type UnusedImageRef struct {
	EntityID string `json:"entityId"`
	Revision int64  `json:"revision"`
}

type DeleteUnusedData struct {
	Deleted    int   `json:"deleted"`
	Skipped    int   `json:"skipped"`
	FreedBytes int64 `json:"freedBytes"`
}

type SetupOutputData struct {
	Mode         string `json:"mode"`
	RecoveryCode string `json:"recoveryCode,omitempty"`
}

type CodeOutputData struct {
	RecoveryCode string `json:"recoveryCode"`
}
