package main

import (
	"context"
	"fmt"
	"hyrule-webserver/internal/handler"
	"hyrule-webserver/internal/hyrule"
	"log"
	"net/http"
	"os"
)

func main() {
	ctx := context.Background()
	hyruleClient := hyrule.New(ctx, &http.Client{}, "https://botw-compendium.herokuapp.com/api/v3")
	handler, err := handler.New(ctx, *hyruleClient)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Handler failed")
		os.Exit(1)
	}

	server := http.Server{
		Addr:    ":8080",
		Handler: handler,
	}
	fmt.Println("Listening to port :8080")
	log.Fatal(server.ListenAndServe())
}
