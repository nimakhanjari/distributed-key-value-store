package main

import (
    "fmt"
    "log"
    "net/http"
    "os"
)

func main() {
    if len(os.Args) < 2 {
        log.Fatal("Usage: ./replica <config.json>")
    }
    configPath := os.Args[1]
    cfg, err := LoadConfig(configPath)
    if err != nil {
        log.Fatalf("Failed to load config: %v", err)
    }

    store := NewStore(cfg.ID)
    peers := cfg.Peers

    // Register HTTP handlers
    http.HandleFunc("/put", func(w http.ResponseWriter, r *http.Request) {
        store.HandleExternalPut(w, r, cfg, peers)
    })
    http.HandleFunc("/get", func(w http.ResponseWriter, r *http.Request) {
        store.HandleExternalGet(w, r, cfg)
    })
    http.HandleFunc("/internal/put", func(w http.ResponseWriter, r *http.Request) {
        store.HandleInternalPut(w, r)
    })

    addr := fmt.Sprintf("0.0.0.0:%d", cfg.Port)
    log.Printf("Replica %d starting on %s (role=%s)", cfg.ID, addr, cfg.Role)
    if err := http.ListenAndServe(addr, nil); err != nil {
        log.Fatal(err)
    }
}
