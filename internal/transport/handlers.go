// Package transport provides HTTP transport layer for the mortgage calculator application.
package transport

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"mortgage-calculator/internal/modules"
)

// MortgageHandler handles HTTP requests for mortgage calculations.
type MortgageHandler struct {
	service modules.Service
}

// NewMortgageHandler creates a new instance of MortgageHandler.
func NewMortgageHandler(service modules.Service) *MortgageHandler {
	return &MortgageHandler{
		service: service,
	}
}

// LoggingMiddleware logs information about HTTP requests.
func LoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		method := c.Request.Method
		path := c.Request.URL.Path
		clientIP := c.ClientIP()

		log.Printf("[%s] %s %s from %s - Starting request",
			time.Now().Format("2006/01/02 15:04:05"),
			method,
			path,
			clientIP)

		c.Next()

		duration := time.Since(start)
		statusCode := c.Writer.Status()
		contentLength := c.Writer.Size()

		log.Printf("[%s] %s %s - Status: %d, Duration: %v, Size: %d bytes",
			time.Now().Format("2006/01/02 15:04:05"),
			method,
			path,
			statusCode,
			duration,
			contentLength)
	}
}

// ExecuteResponse represents the response structure for execute endpoint.
type ExecuteResponse struct {
	Result *modules.MortgageResult `json:"result"`
}

// Execute @Summary Выполнить расчет ипотеки
// @Description Рассчитывает ипотеку на основе входных параметров
// @Tags mortgage
// @Accept json
// @Produce json
// @Param request body modules.MortgageRequest true "Параметры ипотеки"
// @Success 200 {object} ExecuteResponse
// @Failure 400 {object} modules.ErrorResponse
// @Router /execute [post].
func (h *MortgageHandler) Execute(c *gin.Context) {
	var request modules.MortgageRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, modules.ErrorResponse{
			Error: "Invalid request format",
		})
		return
	}

	result, err := h.service.CalculateAndSave(&request)
	if err != nil {
		c.JSON(http.StatusBadRequest, modules.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, ExecuteResponse{
		Result: result,
	})
}

// GetCache @Summary Получить кэш результатов
// @Description Возвращает все сохраненные результаты расчетов
// @Tags mortgage
// @Produce json
// @Success 200 {array} modules.MortgageResult
// @Failure 400 {object} modules.ErrorResponse
// @Router /cache [get].
func (h *MortgageHandler) GetCache(c *gin.Context) {
	results, err := h.service.GetAllResults()
	if err != nil {
		c.JSON(http.StatusBadRequest, modules.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, results)
}
