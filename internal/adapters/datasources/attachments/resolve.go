package attachments

import "os"

type AliasLookup func(sourceID string) (storedID string, found bool, err error)

func ResolveCited(store interface{ Has(string) bool }, lookup AliasLookup, id string) (string, bool, error) {
	if store != nil && store.Has(id) {
		return id, false, nil
	}
	if lookup == nil {
		return id, false, nil
	}
	stored, found, err := lookup(id)
	if err != nil {
		return "", false, err
	}
	if !found || stored == "" {
		return id, false, nil
	}
	return stored, true, nil
}

func ReadCited(store interface {
	Has(string) bool
	Read(string) ([]byte, error)
}, lookup AliasLookup, id string) ([]byte, string, bool, error) {
	real, aliased, err := ResolveCited(store, lookup, id)
	if err != nil {
		return nil, "", false, err
	}
	if store == nil {
		return nil, "", false, os.ErrNotExist
	}
	data, err := store.Read(real)
	return data, real, aliased, err
}
