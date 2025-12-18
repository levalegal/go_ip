package rest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/my-rentesy/geoip-service/internal/cache"
	"github.com/my-rentesy/geoip-service/internal/geoip"
	"github.com/my-rentesy/geoip-service/pkg/models"
	"go.uber.org/zap"
)

// Server представляет REST API сервер
type Server struct {
	service *geoip.Service
	cache   *cache.Cache
	logger  *zap.Logger
	port    int
}

// NewServer создает новый REST сервер
func NewServer(port int, service *geoip.Service, cache *cache.Cache, logger *zap.Logger) *Server {
	return &Server{
		service: service,
		cache:   cache,
		logger:  logger,
		port:    port,
	}
}

// Start запускает REST сервер
func (s *Server) Start() error {
	mux := http.NewServeMux()

	// Регистрация маршрутов
	mux.HandleFunc("/api/v1/ip/", s.handleLookupIP)
	mux.HandleFunc("/api/v1/ip/batch", s.handleBatchLookup)
	mux.HandleFunc("/health", s.handleHealth)

	// CORS middleware
	handler := corsMiddleware(mux)

	addr := fmt.Sprintf(":%d", s.port)
	s.logger.Info("Starting REST server", zap.String("address", addr))

	if err := http.ListenAndServe(addr, handler); err != nil {
		return fmt.Errorf("failed to serve REST: %w", err)
	}

	return nil
}

// handleLookupIP обрабатывает запрос на поиск геолокации по IP
func (s *Server) handleLookupIP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Извлечение IP из пути /api/v1/ip/{ip}
	ip := r.URL.Path[len("/api/v1/ip/"):]
	if ip == "" {
		http.Error(w, "IP address is required", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	// Валидация IP
	if err := geoip.ValidateIP(ip); err != nil {
		s.writeError(w, http.StatusBadRequest, "Invalid IP address", err)
		return
	}

	// Попытка получить из кеша
	if s.cache != nil {
		cached, err := s.cache.Get(ctx, ip)
		if err == nil && cached != nil {
			s.logger.Debug("Cache hit", zap.String("ip", ip))
			s.writeJSON(w, http.StatusOK, cached)
			return
		}
	}

	// Поиск в БД
	result, err := s.service.LookupIP(ctx, ip)
	if err != nil {
		s.logger.Error("Lookup failed", zap.String("ip", ip), zap.Error(err))
		s.writeError(w, http.StatusInternalServerError, "Failed to lookup IP", err)
		return
	}

	// Сохранение в кеш
	if s.cache != nil {
		if err := s.cache.Set(ctx, ip, result); err != nil {
			s.logger.Warn("Cache set error", zap.Error(err))
		}
	}

	s.writeJSON(w, http.StatusOK, result)
}

// handleBatchLookup обрабатывает массовый запрос
func (s *Server) handleBatchLookup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.BatchLookupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if len(req.IPs) == 0 {
		http.Error(w, "At least one IP address is required", http.StatusBadRequest)
		return
	}

	if len(req.IPs) > 100 {
		http.Error(w, "Maximum 100 IP addresses allowed", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	results, err := s.service.BatchLookupIP(ctx, req.IPs)
	if err != nil {
		s.logger.Error("Batch lookup failed", zap.Error(err))
		s.writeError(w, http.StatusInternalServerError, "Failed to perform batch lookup", err)
		return
	}

	response := models.BatchLookupResponse{
		Results: results,
	}

	s.writeJSON(w, http.StatusOK, response)
}

// handleHealth обрабатывает health check
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	services := make(map[string]string)
	status := "healthy"

	// Проверка Redis
	if s.cache != nil {
		if err := s.cache.Ping(ctx); err != nil {
			services["redis"] = "unhealthy"
			status = "degraded"
		} else {
			services["redis"] = "healthy"
		}
	} else {
		services["redis"] = "not configured"
	}

	services["maxmind"] = "healthy"

	response := map[string]interface{}{
		"status":   status,
		"services": services,
	}

	s.writeJSON(w, http.StatusOK, response)
}

// writeJSON записывает JSON ответ
func (s *Server) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		s.logger.Error("Failed to encode JSON", zap.Error(err))
	}
}

// writeError записывает ошибку
func (s *Server) writeError(w http.ResponseWriter, status int, message string, err error) {
	response := models.ErrorResponse{
		Error:   message,
		Message: err.Error(),
		Code:    status,
	}
	s.writeJSON(w, status, response)
}

// corsMiddleware добавляет CORS заголовки
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

