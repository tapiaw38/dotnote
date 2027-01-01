//go:build android || ios

package codeeditor

import (
	"dotnote/internal/domain"
)

type launcher struct{}

func New() Launcher { return launcher{} }

func findProgram(string) (string, error) { return "", ErrEditorConfiguration }

func (launcher) Editors() []string { return nil }

func (launcher) Terminals() []string { return nil }

func (launcher) Validate(domain.CodeEditorSettings) error { return ErrEditorConfiguration }

func (launcher) Resolve(string, bool, domain.CodeLink) (*ResolvedFile, error) {
	return nil, ErrCodeFileUnavailable
}

func (launcher) Open(domain.CodeEditorSettings, *ResolvedFile, int) error {
	return ErrCodeFileUnavailable
}
