package bridge

import (
	"strings"
	"unicode"

	"dotnote/internal/domain"
	"dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

func requestOrigin(client *session, input map[string]any, now int64) (*domain.NoteOrigin, error) {
	origin := &domain.NoteOrigin{Client: client.Client.Name, Project: projectName(client.Client.Project), At: now}
	value, exists := input["origin"]
	if !exists {
		return origin, nil
	}
	fields, ok := value.(map[string]any)
	if !ok {
		return nil, invalidOrigin()
	}
	project, ok := fields["project"].(string)
	if !ok {
		return nil, invalidOrigin()
	}
	branch, ok := fields["branch"].(string)
	if !ok {
		return nil, invalidOrigin()
	}
	commit, ok := fields["commit"].(string)
	if !ok || !validProject(project) || !validOriginText(branch, 256) || !validCommit(commit) {
		return nil, invalidOrigin()
	}
	origin.Project = project
	origin.Branch = branch
	origin.Commit = commit
	return origin, nil
}

func projectName(value string) string {
	parts := strings.FieldsFunc(value, func(character rune) bool { return character == '/' || character == '\\' })
	if len(parts) == 0 {
		return ""
	}
	return parts[len(parts)-1]
}

func validProject(value string) bool {
	return value != "." && value != ".." && !strings.ContainsAny(value, "/\\") && validOriginText(value, 128)
}

func validOriginText(value string, maximum int) bool {
	if len(value) > maximum {
		return false
	}
	for _, character := range value {
		if unicode.IsControl(character) {
			return false
		}
	}
	return true
}

func validCommit(value string) bool {
	if value == "" {
		return true
	}
	if len(value) < 7 || len(value) > 64 {
		return false
	}
	for _, character := range value {
		if !strings.ContainsRune("0123456789abcdefABCDEF", character) {
			return false
		}
	}
	return true
}

func invalidOrigin() error {
	return errors.NewApplicationError(mappings.AgentOriginInvalidError, nil)
}
