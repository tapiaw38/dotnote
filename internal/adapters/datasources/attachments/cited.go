package attachments

type Cited struct {
	store  Repository
	lookup AliasLookup
}

func NewCited(store Repository, lookup AliasLookup) Cited {
	return Cited{store: store, lookup: lookup}
}

func (c Cited) Resolve(id string) (string, bool, error) {
	return ResolveCited(c.store, c.lookup, id)
}

func (c Cited) Read(id string) ([]byte, error) {
	real, _, err := c.Resolve(id)
	if err != nil {
		return nil, err
	}
	return c.store.Read(real)
}

func (c Cited) ReferenceName(source, id string) (string, bool) {
	return c.store.ReferenceName(source, id)
}

func (c Cited) MatchesImageExtension(name string, data []byte) bool {
	return c.store.MatchesImageExtension(name, data)
}

func (c Cited) AddWithCommit(name string, data []byte, commit func(id, label string) error) (string, string, error) {
	return c.store.AddWithCommit(name, data, commit)
}
