package handler

import (
	"encoding/json"
	"net/http"
)

func (h *Handler) GetAllEntries(w http.ResponseWriter, r *http.Request) {
	entries, err := h.HyruleClient.GetAllEntries()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(entries); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) GetEntry(w http.ResponseWriter, r *http.Request) {
	entryQuery := r.PathValue("entry")
	entry, err := h.HyruleClient.GetEntry(entryQuery)
	if err != nil {
		http.Error(w, "asd", http.StatusInternalServerError)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(entry); err != nil {
		http.Error(w, "asd", http.StatusInternalServerError)
	}
}
