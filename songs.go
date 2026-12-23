package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/wung-s/thotrinla-web/internal/obs"
)

const (
	catalogueVersion = "2"
	lastSongNumber   = 546
)

//go:embed lyrics/*
var lyricsFiles embed.FS

type song struct {
	Number int        `json:"number"`
	Title  string     `json:"title"`
	Author string     `json:"author"`
	Verses [][]string `json:"verses"`
	Chorus []string   `json:"chorus"`
}

func songsVersion(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, r, struct {
		Version string `json:"version"`
	}{Version: catalogueVersion})
}

func findSong(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	lyrics, err := getLyrics(id)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			slog.ErrorContext(r.Context(), "read song", slog.Int(obs.SongID, id), obs.ErrorField(err))
			obs.RecordError(r.Context(), err, "")
		}
		w.WriteHeader(http.StatusNotFound)
		return
	}
	writeJSON(w, r, lyrics)
}

func listSongs(w http.ResponseWriter, r *http.Request) {
	songs, err := allSongs(r.Context())
	if err != nil {
		failRequest(w, r, "read all songs", err)
		return
	}
	trace.SpanFromContext(r.Context()).SetAttributes(attribute.Int(obs.Count, len(songs)))
	writeJSON(w, r, songs)
}

// allSongs reads every song of the catalogue, leaving out the ones with no file
func allSongs(ctx context.Context) ([]song, error) {
	songs := make([]song, 0, lastSongNumber)
	for i := 1; i <= lastSongNumber; i++ {
		s, err := getLyrics(i)
		if errors.Is(err, fs.ErrNotExist) {
			slog.WarnContext(ctx, "song file is missing", slog.Int(obs.SongID, i))
			continue
		}
		if err != nil {
			return nil, err
		}
		songs = append(songs, s)
	}
	return songs, nil
}

func getLyrics(songNum int) (song, error) {
	content, err := lyricsFiles.ReadFile(fmt.Sprintf("lyrics/%d.json", songNum))
	if err != nil {
		return song{}, fmt.Errorf("read song %d: %w", songNum, err)
	}

	var output song
	if err := json.Unmarshal(content, &output); err != nil {
		return song{}, fmt.Errorf("parse song %d: %w", songNum, err)
	}
	return output, nil
}

func writeJSON(w http.ResponseWriter, r *http.Request, v any) {
	bb, err := json.Marshal(v)
	if err != nil {
		failRequest(w, r, "encode response", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if _, err := w.Write(bb); err != nil {
		slog.ErrorContext(r.Context(), "write response", obs.ErrorField(err))
	}
}
