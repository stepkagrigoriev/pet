package handlers

import (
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

func (h *CardHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	cards := h.repo.GetAll()

	w.Write()
}
