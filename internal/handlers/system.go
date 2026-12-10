package handlers

import (
	"net/http"
)

type SystemHandler struct {
}

func (h *SystemHandler) Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("всё ок"))
}
