package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "time"
)

type PutRequest struct {
    Key       string `json:"key"`
    Value     string `json:"value"`
    Version   int    `json:"version,omitempty"`
    Timestamp int64  `json:"timestamp,omitempty"`
    SenderID  int    `json:"sender_id,omitempty"`
}

type PutResponse struct {
    Success bool   `json:"success"`
    Message string `json:"message"`
}

type GetResponse struct {
    Key       string `json:"key"`
    Value     string `json:"value"`
    Version   int    `json:"version"`
    Timestamp int64  `json:"timestamp"`
    ReplicaID int    `json:"replica_id"`
    Found     bool   `json:"found"`
}


func (s *Store) HandleExternalPut(w http.ResponseWriter, r *http.Request, cfg *Config, peers []string) {
    if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }
    var req PutRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Bad request", http.StatusBadRequest)
        return
    }

    consistency := r.URL.Query().Get("consistency")
    if consistency == "" {
        consistency = "eventual"
    }

    if consistency == "strong" {
        // Only primary handles strong
        if cfg.Role != "primary" {
            http.Error(w, "Strong consistency requests must go to primary", http.StatusBadRequest)
            return
        }
        s.handleStrongPut(w, req, cfg, peers, cfg.ID)
    } else {
        s.handleEventualPut(w, req, cfg, peers, cfg.ID)
    }
}

// handleEventualPut – local update first, then async replicate
func (s *Store) handleEventualPut(w http.ResponseWriter, req PutRequest, cfg *Config, peers []string, replicaID int) {
    // Get next version
    newVersion := s.GetNextVersion(req.Key)
    timestamp := time.Now().UnixNano()

    // Update local immediately with version and timestamp
    s.PutLocalWithMeta(req.Key, req.Value, newVersion, replicaID, timestamp)
    log.Printf("[Replica %d] Eventual PUT %s=%s (v%d, ts=%d) applied locally", cfg.ID, req.Key, req.Value, newVersion, timestamp)

    // Async replication to all peers (including primary if different)
    go func() {
        internalReq := PutRequest{
            Key:       req.Key,
            Value:     req.Value,
            Version:   newVersion,
            Timestamp: timestamp,
            SenderID:  replicaID,
        }
        jsonData, _ := json.Marshal(internalReq)
        for _, peer := range peers {
            url := peer + "/internal/put"
            client := http.Client{Timeout: 2 * time.Second}
            resp, err := client.Post(url, "application/json", bytes.NewReader(jsonData))
            if err != nil {
                log.Printf("[Replica %d] Failed to replicate to %s: %v", cfg.ID, peer, err)
                continue
            }
            resp.Body.Close()
            log.Printf("[Replica %d] Replicated to %s", cfg.ID, peer)
        }
    }()

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(PutResponse{Success: true, Message: "Eventual PUT accepted"})
}

// handleStrongPut – only on primary, sync replication to majority (primary + at least one secondary)
func (s *Store) handleStrongPut(w http.ResponseWriter, req PutRequest, cfg *Config, peers []string, replicaID int) {
    newVersion := s.GetNextVersion(req.Key)
    timestamp := time.Now().UnixNano()

    // We need at least 1 peer (secondary) to acknowledge, plus primary itself = majority (2 out of 3)
    type ack struct {
        peer string
        err  error
    }
    ackChan := make(chan ack, len(peers))
    internalReq := PutRequest{
        Key:       req.Key,
        Value:     req.Value,
        Version:   newVersion,
        Timestamp: timestamp,
        SenderID:  replicaID,
    }
    jsonData, _ := json.Marshal(internalReq)

    for _, peer := range peers {
        go func(p string) {
            client := http.Client{Timeout: 2 * time.Second}
            resp, err := client.Post(p+"/internal/put", "application/json", bytes.NewReader(jsonData))
            if err != nil {
                ackChan <- ack{peer: p, err: err}
                return
            }
            defer resp.Body.Close()
            if resp.StatusCode != http.StatusOK {
                ackChan <- ack{peer: p, err: fmt.Errorf("http %d", resp.StatusCode)}
                return
            }
            ackChan <- ack{peer: p, err: nil}
        }(peer)
    }

    successCount := 0
    // We already have primary itself will commit later, so we need at least 1 secondary ack
    for i := 0; i < len(peers); i++ {
        a := <-ackChan
        if a.err == nil {
            successCount++
            log.Printf("[Primary %d] Got ack from %s", cfg.ID, a.peer)
        } else {
            log.Printf("[Primary %d] No ack from %s: %v", cfg.ID, a.peer, a.err)
        }
    }

    if successCount >= 1 { // primary + 1 secondary = 2 total
        // Commit locally with version and timestamp
        s.PutLocalWithMeta(req.Key, req.Value, newVersion, replicaID, timestamp)
        log.Printf("[Primary %d] Strong PUT %s=%s (v%d, ts=%d) committed (acks=%d)", cfg.ID, req.Key, req.Value, newVersion, timestamp, successCount)
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(PutResponse{Success: true, Message: "Strong PUT committed"})
    } else {
        log.Printf("[Primary %d] Strong PUT failed: only %d secondary acks, need at least 1", cfg.ID, successCount)
        w.WriteHeader(http.StatusServiceUnavailable)
        json.NewEncoder(w).Encode(PutResponse{Success: false, Message: "Majority write failed"})
    }
}

// HandleInternalPut – used for replication between replicas
func (s *Store) HandleInternalPut(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }
    var req PutRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Bad request", http.StatusBadRequest)
        return
    }
    updated := s.PutLocalWithMeta(req.Key, req.Value, req.Version, req.SenderID, req.Timestamp)
    if updated {
        log.Printf("[Internal] Put %s=%s version %d timestamp %d from replica %d accepted", 
            req.Key, req.Value, req.Version, req.Timestamp, req.SenderID)
    } else {
        log.Printf("[Internal] Put %s=%s version %d ignored (older or equal or conflict lost)", 
            req.Key, req.Value, req.Version)
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(PutResponse{Success: updated, Message: "internal replication"})
}

// HandleExternalGet – for client GET
func (s *Store) HandleExternalGet(w http.ResponseWriter, r *http.Request, cfg *Config) {
    key := r.URL.Query().Get("key")
    if key == "" {
        http.Error(w, "missing key", http.StatusBadRequest)
        return
    }
    consistency := r.URL.Query().Get("consistency")
    if consistency == "" {
        consistency = "eventual"
    }
    if consistency == "strong" {
        if cfg.Role != "primary" {
            http.Error(w, "Strong GET must go to primary", http.StatusBadRequest)
            return
        }
    }
    value, version, timestamp, replicaID, found := s.Get(key)
    resp := GetResponse{
        Key:       key,
        Value:     value,
        Version:   version,
        Timestamp: timestamp,
        ReplicaID: replicaID,
        Found:     found,
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(resp)
}
