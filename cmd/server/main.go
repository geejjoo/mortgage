// Package main provides the entry point for the mortgage calculator server.
package main

import (
	"log"

	"mortgage-calculator/internal/bootstrap"
	"mortgage-calculator/internal/config"
)

func main() {
	cfg, err := config.Load("config.yml")
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	app := bootstrap.NewApp(cfg)
	if err = app.Start(); err != nil {
		log.Fatal("Failed to start app:", err)
	}
}
