package main

import (
	"embed"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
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

	http.HandleFunc("/privacy-policy", func(w http.ResponseWriter, r *http.Request) {
		_, err := w.Write([]byte(`User as is: "¯\_(ツ)_/¯"`))
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	})

	// endpoint to accept song number and return lyrics
	http.HandleFunc("GET /songs/{id}", func(w http.ResponseWriter, r *http.Request) {
		songNum := r.PathValue("id")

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

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		data := map[string]string{
			"Region": os.Getenv("FLY_REGION"),
		}

		t.ExecuteTemplate(w, "index.html.tmpl", data)
	})

	log.Println("listening on", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func getLyrics(songNum int) (string, error) {
	content, err := lyricsFiles.ReadFile(fmt.Sprintf("lyrics/%d.json", songNum))
	if err != nil {
		fmt.Println("Error reading embedded file:", err)
		return "", err
	}
	return string(content), nil
}
