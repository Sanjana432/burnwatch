package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

//go:embed web/*
var assets embed.FS

var replayEnd = time.Date(2026, 1, 5, 12, 0, 0, 0, time.UTC)

func handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	query := r.URL.Query()
	objective, err := strconv.Atoi(query.Get("objective"))
	if err != nil || objective < 9000 || objective > 9999 {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Enter an objective of 9000–9999 basis points."})
		return
	}
	data, err := fixture(query.Get("scenario"), replayEnd)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	_ = json.NewEncoder(w).Encode(summarize(data, replayEnd, objective))
}

func main() {
	if len(os.Args) > 1 {
		if os.Args[1] != "replay" {
			log.Fatal("Use replay to evaluate a CSV trace, or run without arguments to serve the workbench.")
		}
		if err := replay(os.Args[2:], os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	web, _ := fs.Sub(assets, "web")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/run", handler)
	mux.Handle("GET /", http.FileServer(http.FS(web)))
	address := os.Getenv("BIND_ADDRESS")
	if address == "" {
		address = "127.0.0.1:8091"
	}
	server := &http.Server{Addr: address, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("Serving http://%s", address)
	log.Fatal(server.ListenAndServe())
}
