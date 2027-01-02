package bridge

import (
	"encoding/base64"
	"errors"
	"net/http"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"

	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

const (
	maxAgentAttachmentRead  = 5 << 20
	maxAgentAttachmentWrite = 350 << 10
)

type AttachmentStore interface {
	Read(id string) ([]byte, error)
	ReferenceName(source, id string) (string, bool)
	MatchesImageExtension(name string, data []byte) bool
	AddWithCommit(name string, data []byte, commit func(id, label string) error) (id, label string, err error)
}

type attachmentReadResult struct {
	Name     string `json:"name"`
	MIMEType string `json:"mimeType"`
	Size     int    `json:"size"`
	Kind     string `json:"kind"`
	Data     []byte `json:"data,omitempty"`
}

func (s *Service) readAttachment(lib *domain.Library, input map[string]any) (attachmentReadResult, string, error) {
	if s.attachments == nil {
		return attachmentReadResult{}, "", apperrors.NewApplicationError(mappings.AgentAttachmentInternalError, nil)
	}
	link, err := noteReference(input)
	if err != nil {
		return attachmentReadResult{}, "", err
	}
	note := s.sharedNoteLocked(lib, link.ID)
	id, _ := input["attachmentId"].(string)
	if note == nil {
		return attachmentReadResult{}, "", apperrors.NewApplicationError(mappings.AgentAttachmentNotFoundError, nil)
	}
	name, found := s.attachments.ReferenceName(note.Body, id)
	if !found {
		return attachmentReadResult{}, "", apperrors.NewApplicationError(mappings.AgentAttachmentNotFoundError, nil)
	}
	real := id
	if resolver, ok := s.attachments.(interface {
		Resolve(string) (string, bool, error)
	}); ok {
		resolved, _, resolveErr := resolver.Resolve(id)
		if resolveErr != nil {
			return attachmentReadResult{}, "", apperrors.NewApplicationError(mappings.AgentAttachmentNotFoundError, nil)
		}
		real = resolved
	}
	data, err := s.attachments.Read(real)
	if err != nil {
		return attachmentReadResult{}, "", apperrors.NewApplicationError(mappings.AgentAttachmentNotFoundError, nil)
	}
	if len(data) > maxAgentAttachmentRead {
		return attachmentReadResult{}, "", apperrors.NewApplicationError(mappings.AgentAttachmentReadSizeInvalidError, nil)
	}
	kind, mime := attachmentContentType(real, data)
	result := attachmentReadResult{Name: name, MIMEType: mime, Size: len(data), Kind: kind}
	if kind == "image" || kind == "text" {
		result.Data = data
	}
	return result, note.ID, nil
}

func attachmentContentType(id string, data []byte) (string, string) {
	switch strings.ToLower(path.Ext(id)) {
	case ".png":
		return "image", "image/png"
	case ".jpg":
		return "image", "image/jpeg"
	case ".gif":
		return "image", "image/gif"
	case ".webp":
		return "image", "image/webp"
	case ".pdf":
		return "metadata", "application/pdf"
	case ".zip":
		return "metadata", "application/zip"
	case ".bin":
		return "metadata", "application/octet-stream"
	}
	mime := http.DetectContentType(data)
	if strings.HasPrefix(mime, "text/") && utf8.Valid(data) {
		return "text", mime
	}
	return "metadata", mime
}

func (s *Service) addAttachment(lib *domain.Library, client *session, input map[string]any) (map[string]any, error) {
	if s.attachments == nil {
		return nil, apperrors.NewApplicationError(mappings.AgentAttachmentInternalError, nil)
	}
	for key := range input {
		if key != "noteId" && key != "version" && key != "name" && key != "data" {
			return nil, apperrors.NewApplicationError(mappings.AgentAttachmentDataInvalidError, nil)
		}
	}
	note, _, err := s.noteToChangeLocked(lib, client, input, mappings.AgentVersionConflictError)
	if err != nil {
		return nil, err
	}
	name, ok := input["name"].(string)
	if !ok || !validAgentAttachmentName(name) {
		return nil, apperrors.NewApplicationError(mappings.AgentAttachmentNameInvalidError, nil)
	}
	encoded, ok := input["data"].(string)
	if !ok || encoded == "" {
		return nil, apperrors.NewApplicationError(mappings.AgentAttachmentDataInvalidError, nil)
	}
	if len(encoded) > base64.StdEncoding.EncodedLen(maxAgentAttachmentWrite) {
		return nil, apperrors.NewApplicationError(mappings.AgentAttachmentUploadSizeInvalidError, nil)
	}
	data, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.AgentAttachmentDataInvalidError, nil)
	}
	if len(data) == 0 || len(data) > maxAgentAttachmentWrite {
		return nil, apperrors.NewApplicationError(mappings.AgentAttachmentUploadSizeInvalidError, nil)
	}
	if !s.attachments.MatchesImageExtension(name, data) {
		return nil, apperrors.NewApplicationError(mappings.AgentAttachmentImageInvalidError, nil)
	}
	var reference string
	_, _, err = s.attachments.AddWithCommit(name, data, func(id, label string) error {
		reference = (domain.Attachment{ID: id, Name: label}).MarkdownReference()
		body := appendAttachmentReference(note.Body, reference)
		_, updateErr := s.directWriteTool(lib, client, "update_note", map[string]any{"noteId": note.ID, "version": input["version"], "body": body})
		return updateErr
	})
	if err != nil {
		var appErr apperrors.ApplicationError
		if errors.As(err, &appErr) {
			return nil, appErr
		}
		return nil, apperrors.NewApplicationError(mappings.AgentAttachmentInternalError, nil)
	}
	return map[string]any{"id": note.ID, "status": "saved", "reference": reference}, nil
}

func validAgentAttachmentName(name string) bool {
	if name == "" || strings.TrimSpace(name) != name || name == "." || name == ".." || strings.ContainsAny(name, "/\\:") || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 130 {
		return false
	}
	for _, r := range name {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return false
		}
	}
	return true
}

func appendAttachmentReference(body, reference string) string {
	if body == "" || strings.HasSuffix(body, "\n\n") {
		return body + reference
	}
	if strings.HasSuffix(body, "\n") {
		return body + "\n" + reference
	}
	return body + "\n\n" + reference
}
