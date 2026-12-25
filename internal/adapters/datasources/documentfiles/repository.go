package documentfiles

import (
	"os"
	"path/filepath"

	"dotnote/internal/platform/fsutil"
)

//go:generate mockgen -source=repository.go -destination=mocks/repository_mock.go -package=mocks

type (
	Repository interface {
		Write(path string, data []byte) error
	}

	repository struct{}
)

func New() Repository { return repository{} }

func (repository) Write(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return fsutil.WriteFile(path, data)
}
