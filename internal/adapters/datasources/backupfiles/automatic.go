package backupfiles

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/platform/fsutil"
)

const automaticFolder = "Dotnote Backup"

type (
	marker struct {
		Format  string `json:"format"`
		Version int    `json:"version"`
		Owner   string `json:"owner"`
	}

	automaticBackupJSON struct {
		Owner  string `json:"owner"`
		Folder string `json:"folder"`
	}
)

func (s *Store) Resolve(path string) (string, error) { return filepath.EvalSymlinks(path) }

func (s *Store) Load(profile string) (domain.AutomaticBackupConfig, error) {
	data, err := os.ReadFile(filepath.Join(profile, "backup-settings.json"))
	if os.IsNotExist(err) {
		return domain.AutomaticBackupConfig{}, nil
	}
	if err != nil {
		return domain.AutomaticBackupConfig{}, err
	}
	var raw automaticBackupJSON
	if json.Unmarshal(data, &raw) != nil {
		return domain.AutomaticBackupConfig{}, nil
	}
	cfg := domain.AutomaticBackupConfig(raw)
	if !cfg.ValidOwner() || cfg.Folder != "" && !filepath.IsAbs(cfg.Folder) {
		return domain.AutomaticBackupConfig{}, nil
	}
	return cfg, nil
}

func (s *Store) Save(profile string, c domain.AutomaticBackupConfig) error {
	if err := os.MkdirAll(profile, 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(automaticBackupJSON(c), "", "  ")
	if err != nil {
		return err
	}
	return fsutil.WriteFile(filepath.Join(profile, "backup-settings.json"), append(data, '\n'))
}

func (s *Store) Prepare(parent, owner string) (string, error) {
	root := filepath.Join(parent, automaticFolder)
	created := false
	if err := os.Mkdir(root, 0700); err == nil {
		created = true
	} else if !errors.Is(err, os.ErrExist) {
		return "", err
	}
	if created {
		if err := os.Mkdir(filepath.Join(root, "data"), 0700); err != nil {
			return "", err
		}
		identity, _ := json.Marshal(marker{Format: "dotnote-automatic-backup", Version: 1, Owner: owner})
		f, err := fsutil.OpenNoFollow(filepath.Join(root, ".dotnote-backup.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return "", err
		}
		_, err = f.Write(identity)
		closeErr := f.Close()
		if err != nil {
			return "", err
		}
		if closeErr != nil {
			return "", closeErr
		}
	}
	return s.Verify(parent, owner)
}

func (s *Store) Verify(parent, owner string) (string, error) {
	root := filepath.Join(parent, automaticFolder)
	info, err := os.Lstat(root)
	if err != nil {
		return "", err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", apperrors.NewApplicationError(mappings.BackupFolderTypeError, nil)
	}
	path := filepath.Join(root, ".dotnote-backup.json")
	f, err := fsutil.OpenNoFollow(path, os.O_RDONLY, 0)
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err = f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1024 {
		return "", apperrors.NewApplicationError(mappings.BackupFolderInvalidError, nil)
	}
	var m marker
	if err = json.NewDecoder(f).Decode(&m); err != nil || m.Format != "dotnote-automatic-backup" || m.Version != 1 || owner != "" && m.Owner != owner {
		return "", apperrors.NewApplicationError(mappings.BackupFolderForeignError, nil)
	}
	dataDir := filepath.Join(root, "data")
	info, err = os.Lstat(dataDir)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", apperrors.NewApplicationError(mappings.BackupFolderInvalidError, nil)
	}
	return filepath.Join(dataDir, "library.sqlite"), nil
}

func AutomaticBackupPath(parent string) string {
	return filepath.Join(parent, strings.TrimSpace(automaticFolder), "data", "library.sqlite")
}
