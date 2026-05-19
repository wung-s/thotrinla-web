package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/joho/godotenv"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

//go:embed lyrics/*
var lyricsFiles embed.FS

//go:embed privacy-policy.md
var privacyPolicyMD []byte

var privacyPolicyHTML []byte

func init() {
	var body bytes.Buffer
	md := goldmark.New(goldmark.WithExtensions(extension.Table))
	if err := md.Convert(privacyPolicyMD, &body); err != nil {
		log.Fatalf("failed to render privacy policy markdown: %v", err)
	}

	var page bytes.Buffer
	page.WriteString(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Privacy Policy — Thotrin La</title>
<style>
:root { color-scheme: light dark; }
body { max-width: 760px; margin: 2rem auto; padding: 0 1rem; font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif; line-height: 1.55; }
h1, h2, h3 { line-height: 1.25; }
h1 { font-size: 1.9rem; }
h2 { font-size: 1.4rem; margin-top: 2rem; }
h3 { font-size: 1.1rem; }
hr { border: none; border-top: 1px solid #ccc; margin: 2rem 0; }
table { border-collapse: collapse; width: 100%; margin: 1rem 0; font-size: 0.95rem; }
th, td { border: 1px solid #999; padding: 0.5rem 0.75rem; text-align: left; vertical-align: top; }
th { background: rgba(0,0,0,0.04); }
code { background: rgba(0,0,0,0.06); padding: 0.1rem 0.3rem; border-radius: 3px; font-size: 0.9em; }
@media (prefers-color-scheme: dark) {
  th { background: rgba(255,255,255,0.08); }
  code { background: rgba(255,255,255,0.1); }
  hr { border-top-color: #555; }
  th, td { border-color: #555; }
}
</style>
</head>
<body>
`)
	page.Write(body.Bytes())
	page.WriteString("</body>\n</html>\n")
	privacyPolicyHTML = page.Bytes()
}

func Authenticate(key string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			tokenStr := r.Header.Get("x-token")
			if tokenStr == "" || tokenStr != key {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}

			next.ServeHTTP(w, r)
		}
		return http.HandlerFunc(fn)
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	isLocal := os.Getenv("MODE") != "prod"
	if isLocal {
		if err := godotenv.Load(); err != nil {
			fmt.Println("could not load environment")
		}
	}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Thotrinla Web API"))
	})

	type pageTrackingReq struct {
		DeviceName         string `json:"deviceName"`
		DeviceManufacturer string `json:"deviceManufacturer"`
		DeviceModelName    string `json:"deviceModelName"`
	}

	authkey := os.Getenv("API_KEY")
	if authkey == "" {
		log.Fatal("API_KEY is not set")
	}

	r.Get("/privacy-policy", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if _, err := w.Write(privacyPolicyHTML); err != nil {
			log.Printf("write privacy policy: %v", err)
		}
	})

	r.Route("/views", func(r chi.Router) {
		r.Use(Authenticate(authkey))
		r.Post("/songs/{songID}", func(w http.ResponseWriter, r *http.Request) {
			var payload pageTrackingReq
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			log.Printf("%+v", payload)

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
		})

		r.Post("/theme", func(w http.ResponseWriter, r *http.Request) {
			var payload pageTrackingReq
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			log.Printf("%+v", payload)

			w.WriteHeader(http.StatusOK)
		})

		r.Post("/favourites", func(w http.ResponseWriter, r *http.Request) {
			var payload pageTrackingReq
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			log.Printf("%+v", payload)

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
		})

		r.Post("/about", func(w http.ResponseWriter, r *http.Request) {
			var payload pageTrackingReq
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			log.Printf("%+v", payload)

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
		})
	})

	r.Route("/songs", func(r chi.Router) {
		r.Use(Authenticate(authkey))
		r.Post("/{songID}/favourites", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
		})

		r.Delete("/{songID}/favourites", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
		})

		r.Get("/version", func(w http.ResponseWriter, r *http.Request) {
			version := struct {
				Version string `json:"version"`
			}{
				Version: "2",
			}

			bb, err := json.Marshal(version)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			_, err = w.Write(bb)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
		})

		r.Get("/{id}", func(w http.ResponseWriter, r *http.Request) {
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

			bb, err := json.Marshal(lyrics)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			_, err = w.Write(bb)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
		})

		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			var allSongs []song
			for i := 1; i <= 546; i++ {
				song, err := getLyrics(i)
				if err != nil {
					log.Println("error in file", i, err)
					if strings.Contains(err.Error(), "not exist") {
						continue
					}

					w.WriteHeader(http.StatusInternalServerError)
					return
				}

				allSongs = append(allSongs, song)
			}

			bb, err := json.Marshal(allSongs)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			_, err = w.Write(bb)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
		})
	})

	log.Println("Starting server on port", port)
	http.ListenAndServe(fmt.Sprint(":", port), r)
}

type song struct {
	Number int        `json:"number"`
	Title  string     `json:"title"`
	Author string     `json:"author"`
	Verses [][]string `json:"verses"`
	Chorus []string   `json:"chorus"`
}

func getLyrics(songNum int) (song, error) {
	content, err := lyricsFiles.ReadFile(fmt.Sprintf("lyrics/%d.json", songNum))
	if err != nil {
		fmt.Println("Error reading embedded file:", err)
		return song{}, err
	}

	var output song
	if err := json.Unmarshal(content, &output); err != nil {
		return song{}, err
	}
	return output, nil
}
