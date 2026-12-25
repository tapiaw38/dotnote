package foldersync

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf8"

	attachmentstore "dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/platform/fsutil"
)

type (
	Store struct{ profile string }

	LinkedImage struct {
		Data    []byte
		Type    string
		Version string
	}

	folderFileStateJSON struct {
		NoteID   string `json:"noteId"`
		Hash     string `json:"hash"`
		Conflict bool   `json:"conflict,omitempty"`
		Missing  bool   `json:"missing,omitempty"`
		Skip     bool   `json:"skip,omitempty"`
	}

	folderBindingJSON struct {
		NotebookID string                         `json:"notebookId"`
		Folder     string                         `json:"folder"`
		Only       []string                       `json:"only,omitempty"`
		Files      map[string]folderFileStateJSON `json:"files"`
		Conflicts  int                            `json:"conflicts"`
		LastError  string                         `json:"lastError,omitempty"`
		State      string                         `json:"state,omitempty"`
	}

	configJSON struct {
		Bindings []folderBindingJSON `json:"bindings"`
	}
)

func New(profile string) *Store                      { return &Store{profile: profile} }
func (s *Store) Resolve(path string) (string, error) { return filepath.EvalSymlinks(path) }

func (s *Store) ReadConfig() ([]domain.FolderBinding, error) {
	b, err := os.ReadFile(filepath.Join(s.profile, "folder-sync.json"))
	if os.IsNotExist(err) {
		return []domain.FolderBinding{}, nil
	}
	if err != nil {
		return nil, err
	}
	var c configJSON
	if json.Unmarshal(b, &c) != nil || c.Bindings == nil {
		return []domain.FolderBinding{}, nil
	}
	out := make([]domain.FolderBinding, len(c.Bindings))
	for i, raw := range c.Bindings {
		var files map[string]domain.FolderFileState
		if raw.Files != nil {
			files = make(map[string]domain.FolderFileState, len(raw.Files))
			for rel, st := range raw.Files {
				files[rel] = domain.FolderFileState(st)
			}
		}
		out[i] = domain.FolderBinding{
			NotebookID: raw.NotebookID,
			Folder:     raw.Folder,
			Only:       raw.Only,
			Files:      files,
			Conflicts:  raw.Conflicts,
			LastError:  raw.LastError,
			State:      raw.State,
		}
	}
	return out, nil
}

func (s *Store) WriteConfig(bindings []domain.FolderBinding) error {
	if err := os.MkdirAll(s.profile, 0700); err != nil {
		return err
	}
	encoded := make([]folderBindingJSON, len(bindings))
	for i, binding := range bindings {
		var files map[string]folderFileStateJSON
		if binding.Files != nil {
			files = make(map[string]folderFileStateJSON, len(binding.Files))
			for rel, st := range binding.Files {
				files[rel] = folderFileStateJSON(st)
			}
		}
		encoded[i] = folderBindingJSON{
			NotebookID: binding.NotebookID,
			Folder:     binding.Folder,
			Only:       binding.Only,
			Files:      files,
			Conflicts:  binding.Conflicts,
			LastError:  binding.LastError,
			State:      binding.State,
		}
	}
	b, err := json.MarshalIndent(configJSON{Bindings: encoded}, "", "  ")
	if err != nil {
		return err
	}
	return fsutil.WriteFile(filepath.Join(s.profile, "folder-sync.json"), append(b, '\n'))
}

func (s *Store) WriteNote(root, rel, body string) error {
	target, err := resolveTarget(root, rel, true)
	if err != nil {
		return err
	}
	if info, err := os.Lstat(target); err == nil && !info.Mode().IsRegular() {
		return apperrors.NewApplicationError(mappings.FolderSyncDestinationError, nil)
	} else if err != nil && !os.IsNotExist(err) {
		return err
	}
	return fsutil.WriteFile(target, []byte(body))
}

func (s *Store) Available(folder string) bool {
	info, err := os.Stat(folder)
	return err == nil && info.IsDir()
}

func (s *Store) Subfolders(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	names := []string{}
	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}

func (s *Store) IsRepository(dir string) bool {
	_, err := os.Lstat(filepath.Join(dir, ".git"))
	return err == nil
}

func (s *Store) RemoveNote(root, rel string) error {
	target, err := resolveTarget(root, rel, false)
	if err != nil {
		return err
	}
	if err := os.Remove(target); err != nil {
		return err
	}
	real, err := filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	for dir := filepath.Dir(target); dir != real && strings.HasPrefix(dir, real); dir = filepath.Dir(dir) {
		if os.Remove(dir) != nil {
			break
		}
	}
	return nil
}

func (s *Store) ReadImage(folder, rel string, probe bool) (LinkedImage, error) {
	none := LinkedImage{}
	refused := apperrors.NewApplicationError(mappings.FolderSyncNotImageError, nil)
	if resolved, err := filepath.EvalSymlinks(folder); err != nil || resolved != folder {
		return none, refused
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return none, err
	}
	defer root.Close()
	parts := strings.Split(rel, "/")
	var info os.FileInfo
	for i := range parts {
		info, err = root.Lstat(strings.Join(parts[:i+1], "/"))
		if err != nil {
			return none, err
		}
		if last := i == len(parts)-1; last && !info.Mode().IsRegular() || !last && !info.IsDir() {
			return none, refused
		}
	}
	file, err := root.OpenFile(rel, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return none, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) || opened.Size() > domain.MaxAttachmentBytes {
		return none, refused
	}
	limit := int64(domain.MaxAttachmentBytes + 1)
	if probe {
		limit = 64
	}
	data, err := io.ReadAll(io.LimitReader(file, limit))
	if err != nil || len(data) > domain.MaxAttachmentBytes {
		return none, refused
	}
	ext := attachmentstore.RasterExtension(data)
	if ext == "" {
		return none, refused
	}
	if ext == "jpg" {
		ext = "jpeg"
	}
	image := LinkedImage{Type: "image/" + ext, Version: fmt.Sprintf("%d-%d", opened.ModTime().UnixNano(), opened.Size())}
	if !probe {
		image.Data = data
	}
	return image, nil
}

func (s *Store) ReadNote(root, rel string) (string, bool, error) {
	target, err := resolveTarget(root, rel, false)
	if os.IsNotExist(err) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	info, err := os.Lstat(target)
	if os.IsNotExist(err) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	if !info.Mode().IsRegular() || info.Size() > int64(domain.MaxNoteBytes) {
		return "", false, apperrors.NewApplicationError(mappings.FolderSyncUnreadableError, nil)
	}
	b, err := os.ReadFile(target)
	if err != nil {
		return "", false, err
	}
	if !utf8.Valid(b) {
		return "", false, apperrors.NewApplicationError(mappings.FolderSyncEncodingError, nil)
	}
	return strings.TrimPrefix(string(b), "\ufeff"), true, nil
}

func resolveTarget(root, rel string, create bool) (string, error) {
	if filepath.IsAbs(rel) || strings.Contains(rel, "\\") || path.Clean(rel) != rel || rel == "." || strings.HasPrefix(rel, "..") || !filepath.IsLocal(filepath.FromSlash(rel)) {
		return "", apperrors.NewApplicationError(mappings.FolderSyncPathError, nil)
	}
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", apperrors.NewApplicationError(mappings.FolderSyncUnavailableError, err)
	}
	target := filepath.Join(root, filepath.FromSlash(rel))
	if !strings.HasPrefix(target, root+string(filepath.Separator)) {
		return "", apperrors.NewApplicationError(mappings.FolderSyncPathError, nil)
	}
	parent := root
	for _, part := range strings.Split(filepath.Dir(filepath.FromSlash(rel)), string(filepath.Separator)) {
		if part == "." || part == "" {
			continue
		}
		parent = filepath.Join(parent, part)
		info, err := os.Lstat(parent)
		if err == nil {
			if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
				return "", apperrors.NewApplicationError(mappings.FolderSyncSymlinkError, nil)
			}
			continue
		}
		if !os.IsNotExist(err) || !create {
			return "", err
		}
		if err = os.Mkdir(parent, 0700); err != nil {
			return "", err
		}
	}
	return target, nil
}
