package main

import (
	"log"
	"net/http"
	"time"

	"github.com/raressamo/VulnBoard/internal/app"
	"github.com/raressamo/VulnBoard/internal/config"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	db, err := app.OpenDatabase(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	handler, err := app.NewHandler(db, cfg)
	if err != nil {
		return err
	}

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("listening on http://localhost:%s", cfg.Port)
	return server.ListenAndServe()
}
