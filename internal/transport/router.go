// Package transport provides HTTP transport layer for the mortgage calculator application.
package transport

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"mortgage-calculator/internal/modules"
)

// Router handles HTTP routing and server management.
type Router struct {
	engine  *gin.Engine
	server  *http.Server
	handler modules.Handler
	mu      sync.RWMutex
}

// NewRouter creates a new instance of Router.
func NewRouter(handler modules.Handler) *Router {
	engine := gin.New()

	// Middleware
	engine.Use(gin.Recovery())
	engine.Use(LoggingMiddleware())

	return &Router{
		engine:  engine,
		handler: handler,
	}
}

// SetupRoutes configures all application routes.
func (r *Router) SetupRoutes() {
	api := r.engine.Group("")
	api.POST("/execute", r.handler.Execute)
	api.GET("/cache", r.handler.GetCache)

	r.engine.Static("/swagger", "./docs")
	r.engine.GET("/swagger", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/swagger/index.html")
	})

	r.engine.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
}

// Run starts the HTTP server.
func (r *Router) Run(addr string) error {
	r.mu.Lock()
	r.server = &http.Server{
		Addr:         addr,
		Handler:      r.engine,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
	r.mu.Unlock()

	return fmt.Errorf("server error: %w", r.server.ListenAndServe())
}

// GetServer safely returns the HTTP server instance.
func (r *Router) GetServer() *http.Server {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.server
}

// Shutdown gracefully stops the HTTP server.
func (r *Router) Shutdown(ctx context.Context) error {
	r.mu.RLock()
	server := r.server
	r.mu.RUnlock()
	
	if server != nil {
		return fmt.Errorf("shutdown error: %w", server.Shutdown(ctx))
	}
	return nil
}
