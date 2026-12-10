package collections

import "sync"

type CollectionMemoryRepository struct {
	mu     sync.RWMutex
	lastID uint32
	data   []*Collection
}

var _ CollectionRepository = &CollectionMemoryRepository{}

func NewCollectionsMemoryRepository() *CollectionMemoryRepository {
	return &CollectionMemoryRepository{
		data: make([]*Collection, 0, 16),
	}
}

func (repo *CollectionMemoryRepository) GetAll() []*Collection {
	repo.mu.RLock()
	defer repo.mu.RUnlock()

	all := make([]*Collection, len(repo.data))
	for i, collection := range repo.data {
		collectionCopy := *collection
		all[i] = &collectionCopy
	}
	return all
}

func (repo *CollectionMemoryRepository) GetByID(id uint32) (*Collection, error) {
	repo.mu.RLock()
	defer repo.mu.RUnlock()

	for _, collection := range repo.data {
		if collection.ID == id {
			collectionCopy := *collection
			return &collectionCopy, nil
		}
	}
	return nil, ErrNotFound
}

func (repo *CollectionMemoryRepository) Add(collection *Collection) uint32 {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	repo.lastID++
	collectionCopy := *collection
	collectionCopy.ID = repo.lastID
	repo.data = append(repo.data, &collectionCopy)
	return repo.lastID
}

func (repo *CollectionMemoryRepository) Delete(id uint32) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	idx := -1
	for i, collection := range repo.data {
		if collection.ID == id {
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

func (repo *CollectionMemoryRepository) Update(collection *Collection) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	for _, item := range repo.data {
		if item.ID == collection.ID {
			item.Title = collection.Title
			return nil
		}
	}
	return ErrNotFound
}
