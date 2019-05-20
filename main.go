package main

import (
    "context"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "mobile-api/routes"
    "mobile-api/store"
)

func main() {
// 2019: plain net/http, no mux library.
    db, err := store.Open("mobile.db")
    if err != nil {
        log.Fatal("store:", err)
    }

    mux := http.NewServeMux()
    routes.Register(mux, db)

    srv := &http.Server{
        Addr:         ":8080",
        Handler:      mux,
        ReadTimeout:  10 * time.Second,
        WriteTimeout: 15 * time.Second,
    }

    ctx, stop := signal.NotifyContext(
        context.Background(), syscall.SIGINT,
        syscall.SIGTERM)
    defer stop()

    go func() {
        log.Printf("mobile-api on :8080")
        if err := srv.ListenAndServe(); err != nil &&
            err != http.ErrServerClosed {
            log.Fatal(err)
        }
    }()
    <-ctx.Done()

    shutdown, cancel := context.WithTimeout(
        context.Background(), 5*time.Second)
    defer cancel()
    _ = srv.Shutdown(shutdown)
    _ = db.Close()
    log.Println("bye")
    _ = os.Getenv("unused")
}
