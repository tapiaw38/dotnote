package attachments

import (
	"crypto/sha256"
	"dotnote/internal/domain"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	markdownadapter "dotnote/internal/adapters/markdown"
	"dotnote/internal/platform/fsutil"
)

var idPattern = regexp.MustCompile(`^[a-f0-9]{64}\.[a-z0-9]{1,10}$`)
var mediaTypes = map[string]string{"png": "image/png", "jpg": "image/jpeg", "gif": "image/gif", "webp": "image/webp"}

type Store struct{ profile string }

func New(profile string) Repository { return &Store{profile: profile} }
func (s *Store) root(create bool) (string, error) {
	root := filepath.Join(s.profile, "attachments")
	if create {
		if err := os.MkdirAll(root, 0o700); err != nil {
			return "", err
		}
		if err := os.Chmod(root, 0o700); err != nil {
			return "", err
		}
	}
	info, err := os.Lstat(root)
	if err != nil {
		return "", err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("attachment directory is not a regular directory")
	}
	return root, nil
}
func (s *Store) Add(name string, data []byte) (string, string, error) {
	if len(data) == 0 || len(data) > domain.MaxAttachmentBytes {
		return "", "", ErrInvalidSize
	}
	label := cleanName(name)
	imageExt := RasterExtension(data)
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(label)), ".")
	if imageExt != "" {
		ext = imageExt
	} else if !validExtension(ext) || mediaTypes[ext] != "" {
		ext = "bin"
	}
	digest := sha256.Sum256(data)
	id := hex.EncodeToString(digest[:]) + "." + ext
	root, err := s.root(true)
	if err != nil {
		return "", "", err
	}
	target := filepath.Join(root, id)
	if existing, err := s.readPath(target); err == nil {
		if string(existing) != string(data) {
			return "", "", errors.New("attachment hash collision or damaged file")
		}
		return id, label, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", "", err
	}
	if err := fsutil.WriteFile(target, data); err != nil {
		return "", "", err
	}
	return id, label, nil
}
func (s *Store) Verify(id string, data []byte) error {
	if !idPattern.MatchString(id) || len(data) == 0 || len(data) > domain.MaxAttachmentBytes {
		return errors.New("invalid backup attachment")
	}
	digest := sha256.Sum256(data)
	parts := strings.SplitN(id, ".", 2)
	if hex.EncodeToString(digest[:]) != parts[0] {
		return errors.New("invalid backup attachment")
	}
	if _, image := mediaTypes[parts[1]]; image && RasterExtension(data) != parts[1] {
		return errors.New("invalid backup attachment")
	}
	return nil
}
func (s *Store) Put(id string, data []byte) error {
	if err := s.Verify(id, data); err != nil {
		return err
	}
	root, err := s.root(true)
	if err != nil {
		return err
	}
	target := filepath.Join(root, id)
	if existing, err := s.Read(id); err == nil {
		if string(existing) != string(data) {
			return errors.New("attachment hash collision")
		}
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return fsutil.WriteFile(target, data)
}
func (s *Store) Read(id string) ([]byte, error) {
	if !idPattern.MatchString(id) {
		return nil, errors.New("invalid attachment ID")
	}
	root, err := s.root(false)
	if err != nil {
		return nil, err
	}
	data, err := s.readPath(filepath.Join(root, id))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data) > domain.MaxAttachmentBytes {
		return nil, errors.New("attachment is missing, invalid, or damaged")
	}
	digest := sha256.Sum256(data)
	if hex.EncodeToString(digest[:]) != strings.SplitN(id, ".", 2)[0] {
		return nil, errors.New("attachment is missing, invalid, or damaged")
	}
	ext := strings.SplitN(id, ".", 2)[1]
	if _, image := mediaTypes[ext]; image && RasterExtension(data) != ext {
		return nil, errors.New("attachment is missing, invalid, or damaged")
	}
	return data, nil
}
func (s *Store) ReferencedIDs(source string) []string {
	ranges := markdownadapter.AttachmentRanges(source)
	ids := make([]string, len(ranges))
	for i, r := range ranges {
		ids[i] = r.ID
	}
	return ids
}
func (s *Store) ReadMedia(id string) ([]byte, string, error) {
	data, err := s.Read(id)
	if err != nil {
		return nil, "", err
	}
	ext := strings.SplitN(id, ".", 2)[1]
	mime, ok := mediaTypes[ext]
	if !ok {
		return nil, "", errors.New("unsupported media type")
	}
	return data, mime, nil
}
func (s *Store) readPath(path string) ([]byte, error) {
	file, err := fsutil.OpenNoFollow(path, os.O_RDONLY, 0)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > domain.MaxAttachmentBytes {
		return nil, errors.New("attachment is missing, invalid, or damaged")
	}
	data, err := io.ReadAll(io.LimitReader(file, domain.MaxAttachmentBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > domain.MaxAttachmentBytes {
		return nil, errors.New("attachment is missing, invalid, or damaged")
	}
	return data, nil
}
func cleanName(name string) string {
	label := path.Base(strings.ReplaceAll(name, "\\", "/"))
	var out strings.Builder
	for _, r := range label {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || strings.ContainsRune(`<>:"|?*`, r) {
			out.WriteByte('-')
		} else {
			out.WriteRune(r)
		}
	}
	label = strings.TrimSpace(strings.TrimLeft(out.String(), "."))
	runes := []rune(label)
	if len(runes) > 130 {
		label = string(runes[:130])
	}
	if label == "" {
		return "attachment"
	}
	return label
}
func validExtension(ext string) bool {
	if len(ext) < 1 || len(ext) > 10 {
		return false
	}
	for _, r := range ext {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

func RasterExtension(b []byte) string {
	if len(b) >= 24 && string(b[:8]) == "\x89PNG\r\n\x1a\n" && string(b[12:16]) == "IHDR" {
		return "png"
	}
	if len(b) > 4 && b[0] == 0xff && b[1] == 0xd8 && b[2] == 0xff {
		return "jpg"
	}
	if len(b) >= 13 && (string(b[:6]) == "GIF87a" || string(b[:6]) == "GIF89a") {
		return "gif"
	}
	if len(b) >= 16 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WEBP" {
		return "webp"
	}
	return ""
}
