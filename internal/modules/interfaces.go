// Package modules provides domain models and interfaces for the mortgage calculator application.
package modules

import (
	"context"
	"github.com/gin-gonic/gin"
)

// Service defines the business logic interface for mortgage calculations.
type Service interface {
	CalculateAndSave(request *MortgageRequest) (*MortgageResult, error)
	GetAllResults() ([]*MortgageResult, error)
}

// Handler defines the HTTP handler interface for mortgage endpoints.
type Handler interface {
	Execute(c *gin.Context)
	GetCache(c *gin.Context)
}

// Router defines the router interface for setting up HTTP routes.
type Router interface {
	SetupRoutes()
	Run(addr string) error
	Shutdown(ctx context.Context) error
}
