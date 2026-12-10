package collections

import "errors"

var ErrNotFound = errors.New("Collection not found")

type Collection struct {
	ID    uint32
	Title string
}

type CollectionRepository interface {
	GetAll() ([]*Collection, error)
	GetByID(id uint32) (*Collection, error)
	Add(collection *Collection) (uint32, error)
	Delete(id uint32) error
	Update(card *Collection) error
}
