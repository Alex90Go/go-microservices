package config

import (
    "encoding/json"
    "log"
    "os"
)

// Config holds service settings.
type Config struct {
    Name    string `json:"name"`
    Address string `json:"address"`
    LogLevel string `json:"log_level"`
    TimeoutMS int   `json:"timeout_ms"`
}

// Load reads a JSON config file with sane defaults.
func Load(path string) Config {
    c := Config{
        Address:   ":8080",
        LogLevel:  "info",
        TimeoutMS: 5000,
    }
    b, err := os.ReadFile(path)
    if err != nil {
        if !os.IsNotExist(err) {
            log.Fatalf("config: %v", err)
        }
        return c
    }
    if err := json.Unmarshal(b, &c); err != nil {
        log.Fatalf("config: bad json: %v", err)
    }
    if c.Name == "" {
        c.Name = "service"
    }
    return c
}
