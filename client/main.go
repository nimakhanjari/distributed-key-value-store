package main

import (
    "bytes"
    "encoding/json"
    "flag"
    "fmt"
    "io"
    "net/http"
    "time"
)

type PutReq struct {
    Key   string `json:"key"`
    Value string `json:"value"`
}

type PutResp struct {
    Success bool   `json:"success"`
    Message string `json:"message"`
}

type GetResp struct {
    Key     string `json:"key"`
    Value   string `json:"value"`
    Version int    `json:"version"`
    Found   bool   `json:"found"`
}

func main() {
    var (
        addr        string
        consistency string
        op          string
        key         string
        value       string
    )
    flag.StringVar(&addr, "addr", "http://localhost:8081", "Replica address")
    flag.StringVar(&consistency, "consistency", "eventual", "eventual or strong")
    flag.StringVar(&op, "op", "get", "put or get")
    flag.StringVar(&key, "key", "", "key")
    flag.StringVar(&value, "value", "", "value (for put)")
    flag.Parse()

    if key == "" {
        fmt.Println("Error: -key is required")
        return
    }

    client := http.Client{Timeout: 5 * time.Second}

    if op == "put" {
        reqBody := PutReq{Key: key, Value: value}
        jsonData, _ := json.Marshal(reqBody)
        url := fmt.Sprintf("%s/put?consistency=%s", addr, consistency)
        start := time.Now()
        resp, err := client.Post(url, "application/json", bytes.NewReader(jsonData))
        latency := time.Since(start)
        if err != nil {
            fmt.Printf("PUT error: %v\n", err)
            return
        }
        defer resp.Body.Close()
        body, _ := io.ReadAll(resp.Body)
        var pr PutResp
        json.Unmarshal(body, &pr)
        fmt.Printf("PUT latency: %v, success=%v, msg=%s\n", latency, pr.Success, pr.Message)
    } else if op == "get" {
        url := fmt.Sprintf("%s/get?key=%s&consistency=%s", addr, key, consistency)
        start := time.Now()
        resp, err := client.Get(url)
        latency := time.Since(start)
        if err != nil {
            fmt.Printf("GET error: %v\n", err)
            return
        }
        defer resp.Body.Close()
        body, _ := io.ReadAll(resp.Body)
        var gr GetResp
        json.Unmarshal(body, &gr)
        if gr.Found {
            fmt.Printf("GET latency: %v, key=%s, value=%s, version=%d\n", latency, gr.Key, gr.Value, gr.Version)
        } else {
            fmt.Printf("GET latency: %v, key=%s not found\n", latency, gr.Key)
        }
    } else {
        fmt.Println("Unknown op, use put or get")
    }
}
