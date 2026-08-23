package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"elevator/internal/app"
)

func main() {
	addr := flag.String("addr", ":8099", "HTTP listen address")
	data := flag.String("data", "data", "data directory for file persistence")
	flag.Parse()

	application, err := app.New(*data)
	if err != nil {
		log.Fatalf("elevator platform init failed: %v", err)
	}

	server := &http.Server{
		Addr:              *addr,
		Handler:           application.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	go func() {
		log.Printf("elevator platform listening on %s (data=%s)", *addr, *data)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server failed: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown failed: %v", err)
	}
}
