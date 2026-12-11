package cards

import "errors"

var ErrNotFound = errors.New("Card not found")

type Card struct {
	ID       uint32 `json:"id"`
	Title    string `json:"title"`
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

type CardRepository interface {
	GetAll() []*Card
	GetByID(id uint32) (*Card, error)
	Add(card *Card) uint32
	Delete(id uint32) error
	Update(card *Card) error
}
