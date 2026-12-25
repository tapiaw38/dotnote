package domain

const MaxAttachmentBytes = 10 << 20

type Attachment struct {
	ID       string
	Name     string
	MimeType string
	Data     []byte
}

func (a Attachment) ValidSize() bool {
	return len(a.Data) > 0 && len(a.Data) <= MaxAttachmentBytes
}
