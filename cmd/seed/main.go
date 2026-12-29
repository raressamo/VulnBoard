package main

import (
	"log"

	"github.com/raressamo/VulnBoard/internal/app"
	"github.com/raressamo/VulnBoard/internal/config"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
	log.Print("seed finished")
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
	return app.Seed(db)
}
