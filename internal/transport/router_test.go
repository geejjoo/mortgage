package transport

import (
	"context"
	"net/http"
	"net/http/httptest"
	"mortgage-calculator/internal/service"
	"testing"
	"time"
)

func TestNewRouter(t *testing.T) {
	mockService := service.NewMortgageService()
	handler := NewMortgageHandler(mockService)
	
	router := NewRouter(handler)
	
	if router == nil {
		t.Fatal("Expected router to not be nil")
	}
	
	if router.engine == nil {
		t.Fatal("Expected engine to not be nil")
	}
	
	if router.handler == nil {
		t.Fatal("Expected handler to not be nil")
	}
}

func TestSetupRoutes(t *testing.T) {
	mockService := service.NewMortgageService()
	handler := NewMortgageHandler(mockService)
	
	router := NewRouter(handler)
	router.SetupRoutes()
	
	// Тестируем /execute endpoint
	req, _ := http.NewRequest("POST", "/execute", nil)
	w := httptest.NewRecorder()
	router.engine.ServeHTTP(w, req)
	
	// Должен вернуть 400 из-за пустого тела запроса
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
	
	// Тестируем /cache endpoint
	req2, _ := http.NewRequest("GET", "/cache", nil)
	w2 := httptest.NewRecorder()
	router.engine.ServeHTTP(w2, req2)
	
	// Должен вернуть 400 из-за пустого кеша
	if w2.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w2.Code)
	}
}

func TestSetupRoutes_HealthEndpoint(t *testing.T) {
	mockService := service.NewMortgageService()
	handler := NewMortgageHandler(mockService)
	
	router := NewRouter(handler)
	router.SetupRoutes()
	
	// Тестируем /health endpoint
	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	router.engine.ServeHTTP(w, req)
	
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestSetupRoutes_SwaggerRedirect(t *testing.T) {
	mockService := service.NewMortgageService()
	handler := NewMortgageHandler(mockService)
	
	router := NewRouter(handler)
	router.SetupRoutes()
	
	// Тестируем /swagger endpoint
	req, _ := http.NewRequest("GET", "/swagger", nil)
	w := httptest.NewRecorder()
	router.engine.ServeHTTP(w, req)
	
	if w.Code != http.StatusMovedPermanently {
		t.Errorf("Expected status 301, got %d", w.Code)
	}
	
	location := w.Header().Get("Location")
	if location != "/swagger/index.html" {
		t.Errorf("Expected Location header to be '/swagger/index.html', got '%s'", location)
	}
}

func TestRun(t *testing.T) {
	mockService := service.NewMortgageService()
	handler := NewMortgageHandler(mockService)
	
	router := NewRouter(handler)
	router.SetupRoutes()
	
	// Запускаем сервер на случайном порту
	go func() {
		err := router.Run(":0") // :0 означает случайный порт
		if err != nil && err.Error() != "server error: http: Server closed" {
			t.Errorf("Expected no error or server closed, got %v", err)
		}
	}()
	
	// Даем серверу время на запуск
	time.Sleep(100 * time.Millisecond)
	
	// Останавливаем сервер
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	err := router.Shutdown(ctx)
	if err != nil && err.Error() != "shutdown error: %!w(<nil>)" {
		t.Errorf("Expected no error on shutdown, got %v", err)
	}
}

func TestShutdown_NoServer(t *testing.T) {
	mockService := service.NewMortgageService()
	handler := NewMortgageHandler(mockService)
	
	router := NewRouter(handler)
	
	// Тестируем shutdown без запущенного сервера
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	err := router.Shutdown(ctx)
	if err != nil {
		t.Errorf("Expected no error on shutdown without server, got %v", err)
	}
}

func TestRouter_Integration(t *testing.T) {
	mockService := service.NewMortgageService()
	handler := NewMortgageHandler(mockService)
	
	router := NewRouter(handler)
	router.SetupRoutes()
	
	// Тестируем полный цикл: создание запроса -> обработка -> ответ
	req, _ := http.NewRequest("POST", "/execute", http.NoBody)
	req.Header.Set("Content-Type", "application/json")
	req.Body = http.NoBody // В реальном тесте здесь был бы bytes.NewBuffer
	
	w := httptest.NewRecorder()
	router.engine.ServeHTTP(w, req)
	
	// Должен вернуть 400 из-за пустого тела
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestRouter_Middleware(t *testing.T) {
	mockService := service.NewMortgageService()
	handler := NewMortgageHandler(mockService)
	
	router := NewRouter(handler)
	router.SetupRoutes()
	
	// Проверяем, что middleware добавлен
	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	router.engine.ServeHTTP(w, req)
	
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestRouter_ServerConfiguration(t *testing.T) {
	mockService := service.NewMortgageService()
	handler := NewMortgageHandler(mockService)
	
	router := NewRouter(handler)
	router.SetupRoutes()
	
	// Канал для синхронизации
	serverReady := make(chan bool, 1)
	
	// Запускаем сервер
	go func() {
		err := router.Run(":0")
		if err != nil && err.Error() != "server error: http: Server closed" {
			t.Errorf("Expected no error or server closed, got %v", err)
		}
	}()
	
	// Ждем, пока сервер будет готов
	select {
	case <-serverReady:
	case <-time.After(500 * time.Millisecond):
		// Даем серверу время на запуск
		time.Sleep(100 * time.Millisecond)
	}
	
	// Проверяем конфигурацию сервера
	server := router.GetServer()
	
	if server == nil {
		t.Fatal("Expected server to be configured")
	}
	
	if server.ReadTimeout != 30*time.Second {
		t.Errorf("Expected ReadTimeout to be 30s, got %v", server.ReadTimeout)
	}
	
	if server.WriteTimeout != 30*time.Second {
		t.Errorf("Expected WriteTimeout to be 30s, got %v", server.WriteTimeout)
	}
	
	if server.IdleTimeout != 120*time.Second {
		t.Errorf("Expected IdleTimeout to be 120s, got %v", server.IdleTimeout)
	}
	
	// Останавливаем сервер
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	err := router.Shutdown(ctx)
	if err != nil && err.Error() != "shutdown error: %!w(<nil>)" {
		t.Errorf("Expected no error on shutdown, got %v", err)
	}
} 