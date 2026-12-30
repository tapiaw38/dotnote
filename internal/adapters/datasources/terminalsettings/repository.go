package terminalsettings

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"dotnote/internal/platform/fsutil"
)

//go:generate mockgen -source=repository.go -destination=mocks/repository_mock.go -package=mocks

type Repository interface {
	Load() (bool, error)
	Save(bool) error
}

type repository struct{ path string }

func New(profile string) Repository {
	return &repository{path: filepath.Join(profile, "terminal-commands.json")}
}

func (r *repository) Load() (bool, error) {
	data, err := os.ReadFile(r.path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var settings struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.Unmarshal(data, &settings); err != nil {
		return false, err
	}
	return settings.Enabled, nil
}

func (r *repository) Save(enabled bool) error {
	data, err := json.Marshal(struct {
		Enabled bool `json:"enabled"`
	}{Enabled: enabled})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(r.path), 0o700); err != nil {
		return err
	}
	return fsutil.WriteFile(r.path, append(data, '\n'))
}
