package app

import (
	"context"
	"fmt"
	"net/http"

	"elevator/internal/console"
	"elevator/internal/store"
)

// App bundles the file store, the domain services and the HTTP console.
type App struct {
	DataDir string
	Store   *store.FileStore
	Console *console.Server
}

// New opens the file-backed store, wires all domain services, seeds demo data
// and builds the HTTP console.
func New(dataDir string) (*App, error) {
	db, err := store.Open(dataDir)
	if err != nil {
		return nil, fmt.Errorf("open store: %w", err)
	}
	services, err := buildServices(db)
	if err != nil {
		return nil, err
	}
	if err := seed(context.Background(), services); err != nil {
		return nil, fmt.Errorf("seed demo data: %w", err)
	}
	server := console.NewServer(services.ConsoleDeps())
	return &App{DataDir: dataDir, Store: db, Console: server}, nil
}

// Routes returns the chi router backed by the console server.
func (a *App) Routes() http.Handler {
	return a.Console.Routes()
}
