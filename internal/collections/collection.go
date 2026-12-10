package collections

import (
	"pet/internal/cards"
)

type Collection struct {
	Cards []*cards.Card
	Title string
}

type CollectionRepository interface {
	GetAll() ([]*Collection, error)
	GetByID(id uint32) (*Collection, error)
	Add(card *Collection) (uint32, error)
	Delete(id uint32) (bool, error)
	Update(card *Collection) (bool, error)

	
}
