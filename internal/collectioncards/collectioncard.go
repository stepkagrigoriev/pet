package collectioncards

import "errors"

var (
	ErrAlreadyExists = errors.New("relation already exists")
	ErrNotFound      = errors.New("relation not found")
)

type CollectionCardRepository interface {
	Add(collectionID, cardID uint32) error
	Delete(collectionID, cardID uint32) error
	GetCardIDs(collectionID uint32) ([]uint32, error)
	GetCollectionIDs(cardID uint32) ([]uint32, error)
}
