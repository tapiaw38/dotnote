package attachments

import "errors"

//go:generate mockgen -source=repository.go -destination=mocks/repository_mock.go -package=mocks

var (
	ErrInvalidSize   = errors.New("attachments must be between 1 byte and 10 MB")
	ErrInvalidSource = errors.New("choose a nonempty regular file of at most 10 MB")
)

type Repository interface {
	Add(name string, data []byte) (id, label string, err error)
	WithCleanup(func(CleanupFiles) error) error
	AddWithCommit(name string, data []byte, commit func(id, label string) error) (id, label string, err error)
	MatchesImageExtension(name string, data []byte) bool
	ReferenceName(source, id string) (string, bool)
	Put(id string, data []byte) error
	Verify(id string, data []byte) error
	Has(id string) bool
	Read(id string) ([]byte, error)
	ReadMedia(id string) ([]byte, string, error)
	ReferencedIDs(source string) []string
	ReadSource(path string) ([]byte, error)
	WriteCopy(path string, data []byte) error
}
