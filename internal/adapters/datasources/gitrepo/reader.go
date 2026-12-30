package gitrepo

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Info struct {
	Project string
	Branch  string
	Commit  string
}

const maxMetadataSize = 1 << 20

func Read(directory string) (Info, bool) {
	current, err := filepath.EvalSymlinks(directory)
	if err != nil {
		return Info{}, false
	}
	current, err = filepath.Abs(current)
	if err != nil {
		return Info{}, false
	}
	home, _ := os.UserHomeDir()
	if home != "" {
		if resolved, resolveErr := filepath.EvalSymlinks(home); resolveErr == nil {
			home = resolved
		}
		home, _ = filepath.Abs(home)
	}
	for {
		if home != "" && current == home {
			return Info{}, false
		}
		metadata, ok := findGitMetadata(current)
		if ok {
			return readMetadata(current, metadata)
		}
		parent := filepath.Dir(current)
		if parent == current || (home != "" && within(home, current) && !within(home, parent)) {
			return Info{}, false
		}
		current = parent
	}
}

func findGitMetadata(root string) (string, bool) {
	path := filepath.Join(root, ".git")
	info, err := os.Lstat(path)
	if err != nil {
		return "", false
	}
	if info.IsDir() {
		return path, true
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return "", false
	}
	data, err := readLimited(path)
	if err != nil || !strings.HasPrefix(string(data), "gitdir: ") {
		return "", false
	}
	location := strings.TrimSpace(strings.TrimPrefix(string(data), "gitdir: "))
	if location == "" {
		return "", false
	}
	if !filepath.IsAbs(location) {
		location = filepath.Join(root, location)
	}
	resolved, err := filepath.EvalSymlinks(location)
	return resolved, err == nil
}

func readMetadata(workdir, gitdir string) (Info, bool) {
	commonDir := gitdir
	if data, err := readLimited(filepath.Join(gitdir, "commondir")); err == nil {
		location := strings.TrimSpace(string(data))
		if location != "" {
			if !filepath.IsAbs(location) {
				location = filepath.Join(gitdir, location)
			}
			if resolved, resolveErr := filepath.EvalSymlinks(location); resolveErr == nil {
				commonDir = resolved
			}
		}
	}
	head, err := readLimited(filepath.Join(gitdir, "HEAD"))
	if err != nil {
		return Info{}, false
	}
	value := strings.TrimSpace(string(head))
	info := Info{Project: projectName(workdir, commonDir)}
	if strings.HasPrefix(value, "ref: ") {
		ref := strings.TrimSpace(strings.TrimPrefix(value, "ref: "))
		if !strings.HasPrefix(ref, "refs/heads/") || strings.Contains(ref, "..") {
			return info, true
		}
		info.Branch = strings.TrimPrefix(ref, "refs/heads/")
		if info.Branch == ".invalid" {
			info.Branch = ""
			return info, true
		}
		if commit, ok := readRef(commonDir, ref); ok {
			info.Commit = commit
		}
		return info, true
	}
	if validCommit(value) {
		info.Commit = value
	}
	return info, true
}

func projectName(workdir, gitdir string) string {
	if filepath.Base(gitdir) == ".git" {
		return filepath.Base(filepath.Dir(gitdir))
	}
	parts := strings.Split(filepath.ToSlash(gitdir), "/")
	for index := 0; index < len(parts); index++ {
		if parts[index] != "modules" || index+1 >= len(parts) {
			continue
		}
		if strings.Contains(strings.Join(parts[:index], "/"), "/worktrees/") {
			return parts[index+1]
		}
	}
	for index := 0; index+2 < len(parts); index++ {
		if parts[index] == "worktrees" && index >= 3 {
			return parts[index-3]
		}
	}
	return filepath.Base(workdir)
}

func readRef(gitdir, ref string) (string, bool) {
	if filepath.IsAbs(ref) || strings.Contains(ref, "..") {
		return "", false
	}
	if data, err := readLimited(filepath.Join(gitdir, filepath.FromSlash(ref))); err == nil {
		value := strings.TrimSpace(string(data))
		return value, validCommit(value)
	}
	file, err := os.Open(filepath.Join(gitdir, "packed-refs"))
	if err != nil {
		return "", false
	}
	defer file.Close()
	scanner := bufio.NewScanner(io.LimitReader(file, maxMetadataSize))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 2 && fields[1] == ref && validCommit(fields[0]) {
			return fields[0], true
		}
	}
	return "", false
}

func readLimited(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxMetadataSize+1))
	if err != nil || len(data) > maxMetadataSize {
		return nil, os.ErrInvalid
	}
	return data, nil
}

func validCommit(value string) bool {
	if len(value) != 40 && len(value) != 64 {
		return false
	}
	for _, character := range value {
		if !strings.ContainsRune("0123456789abcdefABCDEF", character) {
			return false
		}
	}
	return true
}

func within(base, path string) bool {
	relative, err := filepath.Rel(base, path)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}
