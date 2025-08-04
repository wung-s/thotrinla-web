package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	mode := os.Getenv("APP_MODE")
	if mode != "production" {
		mode = "development"
		if err := godotenv.Load(".env"); err != nil {
			log.Fatalf("Error loading .env file")
		}
	}
	fmt.Printf("### running app in %s mode ### \n", mode)

	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		_, err := w.Write([]byte("."))
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		_, err := w.Write([]byte(`"¯\_(ツ)_/¯"`))
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	})

	http.HandleFunc("/privacy-policy", func(w http.ResponseWriter, r *http.Request) {
		_, err := w.Write([]byte(`User as is: "¯\_(ツ)_/¯"`))
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	})

	port := os.Getenv("PORT")

	log.Println("listening on port: ", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
