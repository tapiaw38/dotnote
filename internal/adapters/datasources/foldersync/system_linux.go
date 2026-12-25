package foldersync

func (s *Store) SystemFolders() []string {
	return []string{"/bin", "/boot", "/dev", "/etc", "/lib", "/lib64", "/proc", "/root", "/sbin", "/sys", "/usr"}
}

func (s *Store) PathKey(rel string) string { return rel }
