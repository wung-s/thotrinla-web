# AGENTS.md

This file provides guidance to AI coding agents when working with code in this repository.

## Overview

Go HTTP API (chi router) behind the Thotrin La hymnal mobile app. It serves song lyrics and receives page-view/favourite events. There is no database: all content is embedded in the binary, and events are only logged or acknowledged.

## Commands

```
API_KEY=dev go run .           # serves on :8080; exits at startup if API_KEY is unset
go build -o /dev/null .        # compile check
go vet ./...
go test -race ./...
```

Tests use Gomega. Run a single case with `go test -run Test_newRouter_statuses/version .`

A plain `go build` overwrites `thotrinla-web`, a compiled binary that is tracked in git; use `-o` to avoid unintended changes to it.

Example authenticated request: `curl -H 'x-token: dev' localhost:8080/songs/1`

## Deployment

Deployed to a VPS via Dokploy, built from the `Dockerfile`. Environment variables are set in Dokploy, not in the repo.

## Configuration

- `API_KEY` (required): compared with the `x-token` header on all `/songs` and `/views` routes. `/` and `/privacy` are public.
- `PORT`: defaults to 8080.
- `MODE`: `.env` is loaded unless this is `prod`. Telemetry is named `thotrinla_<MODE>`, `local` by default.
- `LOG_LEVEL`: `info` by default.
- `OTEL_EXPORTER_OTLP_*`: read by the OTEL SDK itself. Export is off while `OTEL_EXPORTER_OTLP_ENDPOINT` is empty.

## Architecture

`main.go` handles startup and shutdown, `routes.go` the middleware and routes, and `songs.go`, `views.go` and `privacy.go` the handlers. `lyrics/*` and `privacy-policy.md` are compiled in with `go:embed`, so content changes need a rebuild and deploy.

- **Songs**: `lyrics/<n>.json` holds song `n`, and its `number` field matches the filename. `GET /songs/{id}` reads one file; `GET /songs` loops from 1 to `lastSongNumber`. Adding song 547 or later requires raising it.
- **Song schema**: only fields on the `song` struct reach clients. Some files also contain `chorus2` or `blob`, which are silently dropped.
- **Catalogue version**: `GET /songs/version` returns the `catalogueVersion` constant. The app stores the version of the catalogue it last downloaded, and the last lyrics update bumped this value in the same commit. Consider a bump when changing lyrics.
- **Events**: `POST /views/*` logs a `page viewed` record with the view, song and device model. Those logs are the only record of usage. The favourites endpoints under `/songs/{songID}/favourites` return 200 without recording anything.
- **Privacy policy**: `privacy-policy.md` is rendered to HTML once in `init()` and served at `/privacy`. It describes what the app sends to this backend, so keep it in step with changes to collected data.

## Observability

`internal/obs` is ported from [gigor-api](https://github.com/wung-s/gigor-api) and should stay close to it. Logs go through `slog` to stdout and OTLP; otelchi traces each request and httplog logs it. Pass the request context to `slog` calls so exported logs are linked to their trace.

Telemetry leaves the server, so it must hold nothing the privacy policy does not cover:

- `dropClientIP` must stay the first middleware: httplog and otelchi both record IPs.
- `deviceName` is deliberately not decoded, because people put their own name in it.
- Request headers and bodies are not logged. gigor-api's `curl` dump of bad requests is left out because it would log `x-token`.
