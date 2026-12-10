package collectioncards

import (
	"sync"
)

type CollectionCardsMemoryRepository struct {
	mu                sync.RWMutex
	cardsByCollection map[uint32][]uint32
	collectionsByCard map[uint32][]uint32
}

var _ CollectionCardRepository = &CollectionCardsMemoryRepository{}

func NewCollectionCardsMemoryRepository() *CollectionCardsMemoryRepository {
	return &CollectionCardsMemoryRepository{
		cardsByCollection: make(map[uint32][]uint32),
		collectionsByCard: make(map[uint32][]uint32),
	}
}

func (repo *CollectionCardsMemoryRepository) GetCardIDs(collectionID uint32) ([]uint32, error) {
	repo.mu.RLock()
	defer repo.mu.RUnlock()

	if cards, ok := repo.cardsByCollection[collectionID]; ok {
		cardsCopy := make([]uint32, len(cards))
		copy(cardsCopy, cards)
		return cardsCopy, nil
	} else {
		return nil, ErrNotFound
	}
}

func (repo *CollectionCardsMemoryRepository) GetCollectionIDs(cardID uint32) ([]uint32, error) {
	repo.mu.RLock()
	defer repo.mu.RUnlock()

	if collections, ok := repo.collectionsByCard[cardID]; ok {
		collectionsCopy := make([]uint32, len(collections))
		copy(collectionsCopy, collections)
		return collectionsCopy, nil
	} else {
		return nil, ErrNotFound
	}
}

func (repo *CollectionCardsMemoryRepository) Add(collectionID, cardID uint32) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	if _, ok := repo.cardsByCollection[collectionID]; !ok {
		repo.cardsByCollection[collectionID] = []uint32{cardID}
	} else {
		for _, id := range repo.cardsByCollection[collectionID] {
			if id == cardID {
				return ErrAlreadyExists
			}
		}
		repo.cardsByCollection[collectionID] = append(repo.collectionsByCard[collectionID], cardID)
	}

	if _, ok := repo.collectionsByCard[cardID]; !ok {
		repo.collectionsByCard[cardID] = []uint32{collectionID}
	} else {
		for _, id := range repo.collectionsByCard[cardID] {
			if id == collectionID {
				return ErrAlreadyExists
			}
		}
		repo.collectionsByCard[cardID] = append(repo.cardsByCollection[cardID], collectionID)
	}
}

func (repo *CollectionCardsMemoryRepository) Delete(collectionID, cardID uint32) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	idx1, idx2 := -1, -1
	for i, id := range repo.cardsByCollection[collectionID] {
		if id == cardID {
			idx1 = i
			break
		}
	}
	for i, id := range repo.collectionsByCard[cardID] {
		if id == collectionID {
			idx2 = i
			break
		}
	}
	if idx1 < 0 || idx2 < 0 {
		return ErrNotFound
	}
	if idx1 < len(repo.cardsByCollection[collectionID])-1 {
		copy(repo.cardsByCollection[collectionID][idx1:], repo.cardsByCollection[collectionID][idx1+1:])
	}
	l := len(repo.cardsByCollection[collectionID]) - 1
	repo.cardsByCollection[collectionID][l] = 0
	repo.cardsByCollection[collectionID] = repo.cardsByCollection[collectionID][:l]

	if idx2 < len(repo.collectionsByCard[cardID])-1 {
		copy(repo.collectionsByCard[cardID][idx2:], repo.collectionsByCard[cardID][idx2+1:])
	}
	l = len(repo.collectionsByCard[cardID]) - 1
	repo.collectionsByCard[cardID][l] = 0
	repo.collectionsByCard[cardID] = repo.collectionsByCard[cardID][:l]
	return nil
}

/*
 * 	idx := -1
	for i, card := range repo.data {
		if card.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return ErrNotFound
	}
	if idx < len(repo.data)-1 {
		copy(repo.data[idx:], repo.data[idx+1:])
	}
	repo.data[len(repo.data)-1] = nil
	repo.data = repo.data[:len(repo.data)-1]
	return nil
*/
