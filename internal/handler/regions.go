package handler

import (
	"fmt"
	"net/http"
)

func (h *Handler) GetRegion(w http.ResponseWriter, r *http.Request) {
	regionQuery := r.PathValue("region")
	region, err := h.HyruleClient.GetRegion(regionQuery)
	if err != nil {
		http.Error(w, "Error", http.StatusBadRequest)
		return
	}

	fmt.Fprintln(w, "Region: ", region)
}
