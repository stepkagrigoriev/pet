package cards

import "sync"

type CardsMemoryRepository struct {
	mu     sync.RWMutex
	lastID uint32
	data   []*Card
}

var _ CardRepository = &CardsMemoryRepository{}

func NewCardsMemoryRepository() *CardsMemoryRepository {
	return &CardsMemoryRepository{
		data: make([]*Card, 0, 16),
	}
}

func (repo *CardsMemoryRepository) GetAll() []*Card {
	repo.mu.RLock()
	defer repo.mu.RUnlock()

	all := make([]*Card, len(repo.data))
	for i, card := range repo.data {
		cardCopy := *card
		all[i] = &cardCopy
	}
	return all
}

func (repo *CardsMemoryRepository) GetByID(id uint32) (*Card, error) {
	repo.mu.RLock()
	defer repo.mu.RUnlock()

	for _, card := range repo.data {
		if card.ID == id {
			cardCopy := *card
			return &cardCopy, nil
		}
	}
	return nil, ErrNotFound
}

func (repo *CardsMemoryRepository) Add(card *Card) (uint32, error) {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	repo.lastID++
	cardCopy := *card
	cardCopy.ID = repo.lastID
	repo.data = append(repo.data, &cardCopy)
	return repo.lastID, nil
}

func (repo *CardsMemoryRepository) Delete(id uint32) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	idx := -1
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
}

func (repo *CardsMemoryRepository) Update(card *Card) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	for _, item := range repo.data {
		if item.ID == card.ID {
			item.Title = card.Title
			item.Question = card.Question
			item.Answer = card.Answer
			return nil
		}
	}
	return ErrNotFound
}
