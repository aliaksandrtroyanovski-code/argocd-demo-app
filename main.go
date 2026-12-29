package main

import (
	"fmt"
	"log"
	"net/http"
)

var version = "local"

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")

		fmt.Fprintln(w, "Argo CD GitOps Demo Application")
		fmt.Fprintf(w, "Version: %s\n", version)
		fmt.Fprintln(w, "Delivery: GitHub Actions + GHCR + Argo CD")
		fmt.Fprintf(w, "Path: %s\n", r.URL.Path)
	})

	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "OK")
	})

	log.Printf("Starting application version %s on port 8080", version)

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
