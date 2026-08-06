package main

import (
    "encoding/json"
    "os"
)

type Config struct {
    ID    int      `json:"id"`
    Port  int      `json:"port"`
    Peers []string `json:"peers"`
    Role  string   `json:"role"` // "primary" or "secondary"
}

func LoadConfig(path string) (*Config, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, err
    }
    var cfg Config
    err = json.Unmarshal(data, &cfg)
    return &cfg, err
}
