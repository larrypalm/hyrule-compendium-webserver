package handler

import (
	"context"
	"hyrule-webserver/internal/hyrule"
	"net/http"
)

type Handler struct {
	Mux          *http.ServeMux
	HyruleClient *hyrule.Client
}

func New(ctx context.Context, hyruleClient hyrule.Client) (*http.ServeMux, error) {
	handler := &Handler{
		HyruleClient: &hyruleClient,
		Mux:          http.NewServeMux(),
	}

	handler.Mux.HandleFunc("GET /regions/{region}", handler.GetRegion)
	handler.Mux.HandleFunc("GET /compendium/all", handler.GetAllEntries)
	handler.Mux.HandleFunc("GET /compendium/entry/{entry}", handler.GetEntry)
	handler.Mux.HandleFunc("GET /categories/{category}", handler.GetCategory)

	return handler.Mux, nil
}
