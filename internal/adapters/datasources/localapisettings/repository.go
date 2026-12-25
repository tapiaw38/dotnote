package localapisettings

import (
	"encoding/json"
	"os"
	"path/filepath"

	"dotnote/internal/domain"
	"dotnote/internal/platform/fsutil"
)

//go:generate mockgen -source=repository.go -destination=mocks/repository_mock.go -package=mocks

type (
	Repository interface {
		Load() domain.LocalAPISettings
		Save(domain.LocalAPISettings) error
	}

	repository struct{ path string }

	localAPISettingsJSON struct {
		Enabled  bool `json:"enabled"`
		Port     int  `json:"port"`
		ReadOnly bool `json:"readOnly"`
	}
)

func New(profileDir string) Repository {
	return &repository{path: filepath.Join(profileDir, "http-api.json")}
}

func (r *repository) Load() domain.LocalAPISettings {
	settings := domain.LocalAPISettings{Port: domain.DefaultLocalAPIPort}
	data, err := os.ReadFile(r.path)
	if err != nil {
		return settings
	}
	var loaded localAPISettingsJSON
	if json.Unmarshal(data, &loaded) != nil {
		return settings
	}
	parsed := domain.LocalAPISettings(loaded)
	parsed.Normalize()
	return parsed
}

func (r *repository) Save(settings domain.LocalAPISettings) error {
	data, err := json.MarshalIndent(localAPISettingsJSON(settings), "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(r.path), 0o700); err != nil {
		return err
	}
	return fsutil.WriteFile(r.path, append(data, '\n'))
}
