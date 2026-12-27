package domain

import (
	"path"
	"strings"
)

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

func (a Attachment) MarkdownReference() string {
	label := strings.NewReplacer("\\", "\\\\", "[", "\\[", "]", "\\]").Replace(a.Name)
	prefix := ""
	switch path.Ext(a.ID) {
	case ".png", ".jpg", ".gif", ".webp":
		prefix = "!"
	}
	return prefix + "[" + label + "](dotnote-asset:" + a.ID + ")"
}
