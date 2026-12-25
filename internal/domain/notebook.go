package domain

type Notebook struct {
	ID       string
	Name     string
	ParentID *string
	Icon     *string
	Order    *float64
}

func (b Notebook) Clone() Notebook {
	return Notebook{
		ID:       b.ID,
		Name:     b.Name,
		ParentID: cloneValue(b.ParentID),
		Icon:     cloneValue(b.Icon),
		Order:    cloneValue(b.Order),
	}
}

func (b Notebook) HasParent(parentID *string) bool {
	return sameOptionalString(b.ParentID, parentID)
}
