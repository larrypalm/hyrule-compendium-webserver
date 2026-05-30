package handler

import (
	"encoding/json"
	"net/http"
)

func (h *Handler) GetCategory(w http.ResponseWriter, r *http.Request) {
	categoryQuery := r.PathValue("category")

	category, err := h.HyruleClient.GetCategory(categoryQuery)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(category); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
