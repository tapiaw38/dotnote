package bridge

import (
	"strings"
	"unicode"

	"dotnote/internal/domain"
)

func requestOrigin(client *session, input map[string]any, now int64) (*domain.NoteOrigin, error) {
	origin := &domain.NoteOrigin{Client: client.Client.Name, Project: safeProject(projectName(client.Client.Project)), At: now}
	fields, ok := input["origin"].(map[string]any)
	if !ok {
		return origin, nil
	}
	if project, ok := fields["project"].(string); ok && validProject(project) {
		origin.Project = project
	}
	if branch, ok := fields["branch"].(string); ok && validOriginText(branch, 256) {
		origin.Branch = branch
	}
	if commit, ok := fields["commit"].(string); ok && validCommit(commit) {
		origin.Commit = commit
	}
	return origin, nil
}

func safeProject(value string) string {
	if validProject(value) {
		return value
	}
	return ""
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
