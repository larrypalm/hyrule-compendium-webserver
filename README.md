# hyrule-webserver

A simple HTTP server written in Go from scratch, built as a hands-on way to learn the language. No frameworks, no AI assistance — just the Go standard library and figuring things out.

The server acts as a proxy for the [Breath of the Wild Compendium API](https://botw-compendium.herokuapp.com/api/v3), exposing endpoints for entries, categories, and regions from Hyrule.

## Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/compendium/all` | All compendium entries |
| GET | `/compendium/entry/{entry}` | A single entry by name or ID |
| GET | `/categories/{category}` | All entries in a category (e.g. `monsters`, `equipment`) |
| GET | `/regions/{region}` | Region data including shrines and settlements |

## Run

```bash
go run ./cmd/server

Server starts on :8080.

Project structure

cmd/server/       # Entry point
internal/
handler/        # HTTP handlers (routing + request/response)
hyrule/         # Client for the upstream BotW compendium API

Notes

This is a learning project. The code reflects my understanding of Go at the time of writing — expect rough edges and iterative improvements as I go.