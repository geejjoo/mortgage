package transport

import (
	"bytes"
	"encoding/json"
	"mortgage-calculator/internal/modules"
	"mortgage-calculator/internal/service"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	mockService := service.NewMortgageService()
	handler := NewMortgageHandler(mockService)

	router.POST("/execute", handler.Execute)
	router.GET("/cache", handler.GetCache)

	return router
}

func TestExecute_Success(t *testing.T) {
	router := setupTestRouter()

	requestBody := modules.MortgageRequest{
		ObjectCost:     5000000,
		InitialPayment: 1000000,
		Months:         240,
		Program: modules.MortgageProgram{
			Base: true,
		},
	}

	jsonData, _ := json.Marshal(requestBody)

	req, _ := http.NewRequest("POST", "/execute", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response ExecuteResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Result == nil {
		t.Fatal("Expected result to not be nil")
	}

	if response.Result.Aggregates.Rate != 10.0 {
		t.Errorf("Expected rate to be 10.0, got %f", response.Result.Aggregates.Rate)
	}
}

func TestExecute_InvalidJSON(t *testing.T) {
	router := setupTestRouter()

	req, _ := http.NewRequest("POST", "/execute", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestExecute_NoProgramSelected(t *testing.T) {
	router := setupTestRouter()

	requestBody := modules.MortgageRequest{
		ObjectCost:     5000000,
		InitialPayment: 1000000,
		Months:         240,
		Program:        modules.MortgageProgram{},
	}

	jsonData, _ := json.Marshal(requestBody)

	req, _ := http.NewRequest("POST", "/execute", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}

	var errorResponse modules.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &errorResponse)
	if err != nil {
		t.Fatalf("Failed to unmarshal error response: %v", err)
	}

	if errorResponse.Error == "" {
		t.Error("Expected error message")
	}
}

func TestExecute_InitialPaymentTooLow(t *testing.T) {
	router := setupTestRouter()

	requestBody := modules.MortgageRequest{
		ObjectCost:     5000000,
		InitialPayment: 500000, // 10% вместо 20%
		Months:         240,
		Program: modules.MortgageProgram{
			Base: true,
		},
	}

	jsonData, _ := json.Marshal(requestBody)

	req, _ := http.NewRequest("POST", "/execute", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestGetCache_Empty(t *testing.T) {
	router := setupTestRouter()

	req, _ := http.NewRequest("GET", "/cache", nil)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400 for empty cache, got %d", w.Code)
	}
}

func TestGetCache_WithData(t *testing.T) {
	router := setupTestRouter()

	requestBody := modules.MortgageRequest{
		ObjectCost:     5000000,
		InitialPayment: 1000000,
		Months:         240,
		Program: modules.MortgageProgram{
			Base: true,
		},
	}

	jsonData, _ := json.Marshal(requestBody)

	req1, _ := http.NewRequest("POST", "/execute", bytes.NewBuffer(jsonData))
	req1.Header.Set("Content-Type", "application/json")

	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)

	req2, _ := http.NewRequest("GET", "/cache", nil)

	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	if w2.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w2.Code)
	}

	var results []*modules.MortgageResult
	err := json.Unmarshal(w2.Body.Bytes(), &results)
	if err != nil {
		t.Fatalf("Failed to unmarshal cache response: %v", err)
	}

	if len(results) != 1 {
		t.Errorf("Expected 1 result in cache, got %d", len(results))
	}
}

func TestNewMortgageHandler(t *testing.T) {
	mockService := service.NewMortgageService()
	handler := NewMortgageHandler(mockService)

	if handler == nil {
		t.Fatal("Expected handler to not be nil")
	}

	if handler.service == nil {
		t.Fatal("Expected service to not be nil")
	}
}

func TestLoggingMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	
	router.Use(LoggingMiddleware())
	
	router.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "test"})
	})
	
	req, _ := http.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestLoggingMiddleware_WithError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	
	router.Use(LoggingMiddleware())
	
	router.GET("/error", func(c *gin.Context) {
		c.JSON(500, gin.H{"error": "internal error"})
	})
	
	req, _ := http.NewRequest("GET", "/error", nil)
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status 500, got %d", w.Code)
	}
}

func TestLoggingMiddleware_WithClientIP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	
	router.Use(LoggingMiddleware())
	
	router.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "test"})
	})
	
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Forwarded-For", "192.168.1.1")
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestExecute_ServiceError(t *testing.T) {
	router := setupTestRouter()
	
	// Создаем запрос, который вызовет ошибку в сервисе
	requestBody := modules.MortgageRequest{
		ObjectCost:     5000000,
		InitialPayment: 500000, // Недостаточный взнос
		Months:         240,
		Program: modules.MortgageProgram{
			Base: true,
		},
	}
	
	jsonData, _ := json.Marshal(requestBody)
	
	req, _ := http.NewRequest("POST", "/execute", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
	
	var errorResponse modules.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &errorResponse)
	if err != nil {
		t.Fatalf("Failed to unmarshal error response: %v", err)
	}
	
	if errorResponse.Error == "" {
		t.Error("Expected error message")
	}
}

func TestExecute_MultipleProgramsError(t *testing.T) {
	router := setupTestRouter()
	
	requestBody := modules.MortgageRequest{
		ObjectCost:     5000000,
		InitialPayment: 1000000,
		Months:         240,
		Program: modules.MortgageProgram{
			Salary:   true,
			Military: true,
		},
	}
	
	jsonData, _ := json.Marshal(requestBody)
	
	req, _ := http.NewRequest("POST", "/execute", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestExecute_DifferentPrograms(t *testing.T) {
	router := setupTestRouter()
	
	testCases := []struct {
		name     string
		program  modules.MortgageProgram
		expected float64
	}{
		{
			name: "Salary Program",
			program: modules.MortgageProgram{
				Salary: true,
			},
			expected: 8.0,
		},
		{
			name: "Military Program",
			program: modules.MortgageProgram{
				Military: true,
			},
			expected: 9.0,
		},
		{
			name: "Base Program",
			program: modules.MortgageProgram{
				Base: true,
			},
			expected: 10.0,
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			requestBody := modules.MortgageRequest{
				ObjectCost:     5000000,
				InitialPayment: 1000000,
				Months:         240,
				Program:        tc.program,
			}
			
			jsonData, _ := json.Marshal(requestBody)
			
			req, _ := http.NewRequest("POST", "/execute", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")
			
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			
			if w.Code != http.StatusOK {
				t.Errorf("Expected status 200, got %d", w.Code)
			}
			
			var response ExecuteResponse
			err := json.Unmarshal(w.Body.Bytes(), &response)
			if err != nil {
				t.Fatalf("Failed to unmarshal response: %v", err)
			}
			
			if response.Result.Aggregates.Rate != tc.expected {
				t.Errorf("Expected rate %f, got %f", tc.expected, response.Result.Aggregates.Rate)
			}
		})
	}
}

func TestGetCache_ServiceError(t *testing.T) {
	// Создаем новый роутер с пустым сервисом
	gin.SetMode(gin.TestMode)
	router := gin.New()
	
	emptyService := service.NewMortgageService()
	handler := NewMortgageHandler(emptyService)
	
	router.GET("/cache", handler.GetCache)
	
	req, _ := http.NewRequest("GET", "/cache", nil)
	
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400 for empty cache, got %d", w.Code)
	}
	
	var errorResponse modules.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &errorResponse)
	if err != nil {
		t.Fatalf("Failed to unmarshal error response: %v", err)
	}
	
	if errorResponse.Error == "" {
		t.Error("Expected error message")
	}
}

func TestExecute_EdgeCases(t *testing.T) {
	router := setupTestRouter()
	
	testCases := []struct {
		name           string
		objectCost     int64
		initialPayment int64
		months         int
		program        modules.MortgageProgram
		expectError    bool
	}{
		{
			name:           "Minimum valid values",
			objectCost:     1000000,
			initialPayment: 200000,
			months:         12,
			program: modules.MortgageProgram{
				Base: true,
			},
			expectError: false,
		},
		{
			name:           "Full initial payment",
			objectCost:     1000000,
			initialPayment: 1000000,
			months:         240,
			program: modules.MortgageProgram{
				Base: true,
			},
			expectError: false,
		},
		{
			name:           "Zero initial payment",
			objectCost:     1000000,
			initialPayment: 0,
			months:         240,
			program: modules.MortgageProgram{
				Base: true,
			},
			expectError: true,
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			requestBody := modules.MortgageRequest{
				ObjectCost:     tc.objectCost,
				InitialPayment: tc.initialPayment,
				Months:         tc.months,
				Program:        tc.program,
			}
			
			jsonData, _ := json.Marshal(requestBody)
			
			req, _ := http.NewRequest("POST", "/execute", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")
			
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			
			if tc.expectError {
				if w.Code == http.StatusOK {
					t.Error("Expected error but got success")
				}
			} else {
				if w.Code != http.StatusOK {
					t.Errorf("Expected success but got error: %d", w.Code)
				}
			}
		})
	}
}
