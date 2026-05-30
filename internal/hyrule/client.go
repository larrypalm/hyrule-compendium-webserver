package hyrule

import (
	"context"
	"net/http"
)

type Client struct {
	BaseUrl string
	Client  *http.Client
}

func New(ctx context.Context, httpClient *http.Client, baseUrl string) *Client {
	return &Client{
		BaseUrl: baseUrl,
		Client:  httpClient,
	}
}
