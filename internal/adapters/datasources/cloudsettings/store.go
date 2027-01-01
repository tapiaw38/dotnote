package cloudsettings

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"dotnote/internal/domain"
	"dotnote/internal/platform/fsutil"
)

type Store struct{ path string }

type endpointsJSON struct {
	AuthURL string `json:"authUrl"`
	CoreURL string `json:"coreUrl"`
}

func New(profile string) *Store {
	return &Store{path: filepath.Join(profile, "cloud-settings.json")}
}

func (s *Store) Load() (domain.CloudEndpoints, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return domain.CloudEndpoints{}.WithDefaults(), nil
	}
	if err != nil {
		return domain.CloudEndpoints{}, err
	}
	var raw endpointsJSON
	if err := json.Unmarshal(data, &raw); err != nil {
		return domain.CloudEndpoints{}, err
	}
	loaded := domain.CloudEndpoints{AuthURL: raw.AuthURL, CoreURL: raw.CoreURL}.WithDefaults()
	if !domain.ValidCoreURL(loaded.CoreURL) {
		return domain.CloudEndpoints{CoreURL: domain.DefaultCoreURL}, nil
	}
	return loaded, nil
}

func (s *Store) Save(endpoints domain.CloudEndpoints) error {
	normalized := endpoints.Normalized()
	data, err := json.MarshalIndent(endpointsJSON{AuthURL: normalized.AuthURL, CoreURL: normalized.CoreURL}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0700); err != nil {
		return err
	}
	return fsutil.WriteFile(s.path, append(data, '\n'))
}
