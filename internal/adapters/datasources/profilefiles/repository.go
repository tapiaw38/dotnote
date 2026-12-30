package profilefiles

//go:generate mockgen -source=repository.go -destination=mocks/repository_mock.go -package=mocks

const (
	WorkspaceSettingsDocument = "workspace-settings.json"
	UIStateDocument           = "ui-state.json"
	OnboardingDocument        = "onboarding.json"
	CodeFoldersDocument       = "code-folders.json"
	CodeEditorDocument        = "code-editor.json"
)

type Repository interface {
	Read(name string) ([]byte, error)
	Write(name string, data []byte) error
}
