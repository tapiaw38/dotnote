package attachments

import (
	"errors"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	attachmentsRepo "dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

const (
	linkPrefix     = "dotnote-asset:"
	maxNameRunes   = 130
	forbiddenRunes = `<>:"|?*`
)

var attachmentIDPattern = regexp.MustCompile(`^[a-f0-9]{64}\.[a-z0-9]{1,10}$`)

func addAttachment(app *appcontext.Context, name string, data []byte) (string, apperrors.ApplicationError) {
	id, label, err := app.Repositories.Attachments.Add(name, data)
	if errors.Is(err, attachmentsRepo.ErrInvalidSize) {
		return "", apperrors.NewApplicationError(mappings.AttachmentSizeInvalidError, err)
	}
	if err != nil {
		return "", apperrors.NewApplicationError(mappings.AttachmentAddError, err)
	}
	return markdownReference(id, label), nil
}

func markdownReference(id, label string) string {
	label = strings.NewReplacer("\\", "\\\\", "[", "\\[", "]", "\\]").Replace(label)
	prefix := ""
	switch filepath.Ext(id) {
	case ".png", ".jpg", ".gif", ".webp":
		prefix = "!"
	}
	return prefix + "[" + label + "](" + linkPrefix + id + ")"
}

func parseAttachmentURI(uri string) string {
	id, found := strings.CutPrefix(uri, linkPrefix)
	if !found || !attachmentIDPattern.MatchString(id) {
		return ""
	}
	return id
}

func unsafeInFileName(r rune) bool {
	control := r < 0x20 || r >= 0x7f && r <= 0x9f
	bidirectional := r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069
	return control || bidirectional || strings.ContainsRune(forbiddenRunes, r)
}

func safeAttachmentName(name string) string {
	name = path.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.Map(func(r rune) rune {
		if unsafeInFileName(r) {
			return '-'
		}
		return r
	}, name)
	name = strings.TrimSpace(strings.TrimLeft(name, "."))
	if runes := []rune(name); len(runes) > maxNameRunes {
		name = string(runes[:maxNameRunes])
	}
	return name
}
