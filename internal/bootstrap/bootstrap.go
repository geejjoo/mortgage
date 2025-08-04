// Package bootstrap provides application initialization and startup logic.
package bootstrap

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"mortgage-calculator/internal/config"
	"mortgage-calculator/internal/modules"
	"mortgage-calculator/internal/service"
	"mortgage-calculator/internal/transport"
)

// App represents the main application structure.
type App struct {
	config  *config.Config
	router  modules.Router
	handler modules.Handler
	service modules.Service
}

// NewApp creates a new instance of App.
func NewApp(cfg *config.Config) *App {
	mortgageService := service.NewMortgageService()
	handler := transport.NewMortgageHandler(mortgageService)
	router := transport.NewRouter(handler)

	return &App{
		config:  cfg,
		router:  router,
		handler: handler,
		service: mortgageService,
	}
}

// Start initializes and starts the application.
func (app *App) Start() error {
	app.router.SetupRoutes()

	addr := app.config.Server.Host + ":" + fmt.Sprintf("%d", app.config.Server.Port)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("Server starting on %s", addr)
		if err := app.router.Run(addr); err != nil {
			log.Printf("Server error: %v", err)
		}
	}()

	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := app.router.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
		return fmt.Errorf("shutdown error: %w", err)
	}

	log.Println("Server exited")
	return nil
}
