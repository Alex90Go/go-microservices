package main

import (
    "fmt"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "microservice/config"
    "microservice/server"
)

func main() {
    cfg := config.Load("config.json")
    srv := server.New(cfg)

    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

    go func() {
        if err := srv.Listen(); err != nil {
            fmt.Fprintln(os.Stderr, "serve:", err)
            os.Exit(1)
        }
    }()

    <-quit
    fmt.Println("shutting down")
    time.Sleep(500 * time.Millisecond)
}
