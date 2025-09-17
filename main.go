package main

import (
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
)

//go:embed lyrics/*
var lyricsFiles embed.FS

func Authenticate(key string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			tokenStr := r.Header.Get("x-token")
			log.Println("token: ", tokenStr)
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
		_, err := w.Write([]byte(`User as is: "¯\_(ツ)_/¯"`))
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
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
				Version: "1",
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
