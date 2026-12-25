package domain

type AutomaticBackupConfig struct {
	Owner  string
	Folder string
}

func (c AutomaticBackupConfig) Enabled() bool {
	return c.Folder != "" && c.ValidOwner()
}

func (c AutomaticBackupConfig) ValidOwner() bool {
	return len(c.Owner) == 36
}
