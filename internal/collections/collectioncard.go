package collections

type CollectionCardRepository interface {
	Add(collectionID, cardID uint32) error
	Delete(collectionID, cardID uint32) error
	GetCardsIDs(collectionID uint32) ([]uint32, error)
	GetCollectionsIDs(cardID uint32) ([]uint32, error)
}
