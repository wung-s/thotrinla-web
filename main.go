package main

import (
	"embed"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strconv"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
)

//go:embed templates/*
var resources embed.FS

//go:embed lyrics/*
var lyricsFiles embed.FS

var t = template.Must(template.ParseFS(resources, "templates/*"))

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"

	}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ThotRinla Web API"))
	})

	r.Get("/privacy-policy", func(w http.ResponseWriter, r *http.Request) {
		_, err := w.Write([]byte(`User as is: "¯\_(ツ)_/¯"`))
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	})

	r.Get("/songs/{id}", func(w http.ResponseWriter, r *http.Request) {
		songNum := chi.URLParam(r, "id")

		id, err := strconv.Atoi(songNum)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		lyrics, err := getLyrics(id)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		_, err = w.Write([]byte(lyrics))
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
	})

	http.ListenAndServe(fmt.Sprint(":", port), r)
}

func getLyrics(songNum int) (string, error) {
	content, err := lyricsFiles.ReadFile(fmt.Sprintf("lyrics/%d.json", songNum))
	if err != nil {
		fmt.Println("Error reading embedded file:", err)
		return "", err
	}
	return string(content), nil
}
