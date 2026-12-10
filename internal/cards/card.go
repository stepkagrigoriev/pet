package cards

type Card struct {
	ID       uint32
	Title    string
	Question string
	Answer   string
}

type CardRepository interface {
	GetAll() ([]*Card, error)
	GetByID(id uint32) (*Card, error)
	Add(card *Card) (uint32, error)
	Delete(id uint32) (bool, error)
	Update(card *Card) (bool, error)
}
