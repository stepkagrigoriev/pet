package collections

import "errors"

var ErrNotFound = errors.New("Collection not found")

type Collection struct {
	ID    uint32
	Title string
}

type CollectionRepository interface {
	GetAll() []*Collection
	GetByID(id uint32) (*Collection, error)
	Add(collection *Collection) uint32
	Delete(id uint32) error
	Update(card *Collection) error
}
