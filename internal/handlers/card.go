package handlers

import (
	"encoding/json"
	"net/http"
	"pet/internal/cards"
)

type CardHandler struct {
	repo cards.CardRepository
}

func NewCardHandler(repo cards.CardRepository) CardHandler {
	return CardHandler{
		repo: repo,
	}
}

func (h *CardHandler) GetAll(w http.ResponseWriter, _ *http.Request) {
	cards := h.repo.GetAll()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(cards); err != nil {
		http.Error(w, "не удалось сформировать ответ", http.StatusInternalServerError)
		return
	}
}
